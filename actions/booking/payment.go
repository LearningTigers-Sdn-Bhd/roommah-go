package booking

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/urls"

	"app/actions/core"
	"app/actions/ledger"
	"app/integrations/curlec"
	"app/models"
	"app/services"
)

var (
	ErrBookingPaymentRequired = errors.New("Complete payment in Curlec. The booking will confirm after the payment is verified.")
	ErrBookingNoPaymentDue    = errors.New("No payment is due. Confirm the booking to finish.")
)

func StartBookingPayment(ctx context.Context, prop *models.Property, hold models.BookingHold, version string) (ledger.CurlecOrderResult, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (ledger.CurlecOrderResult, error) {
		hold, err := lockBookingHold(ctx, hold)
		if err != nil {
			return ledger.CurlecOrderResult{}, err
		}
		if !hold.IsOpen(date.Now(ctx)) {
			return ledger.CurlecOrderResult{}, ErrBookingHoldOpen
		}
		if existing, err := model.Query[models.GatewayPayment]().WhereEq("property_id", prop.ID).
			WhereEq("booking_hold_id", hold.ID).WhereEq("status", models.GatewayPaymentCreated).First(ctx); err == nil {
			return bookingCheckoutResult(ctx, prop, existing)
		} else if !db.IsNotFound(err) {
			return ledger.CurlecOrderResult{}, err
		}
		settings, err := settingsForBookingHold(ctx, prop, hold)
		if err != nil {
			return ledger.CurlecOrderResult{}, err
		}
		if err := ledger.EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
			return ledger.CurlecOrderResult{}, err
		}
		if err := acceptBookingPrice(ctx, prop, settings, &hold, version); err != nil {
			return ledger.CurlecOrderResult{}, err
		}
		if hold.DueNow.Sign() <= 0 {
			return ledger.CurlecOrderResult{}, ErrBookingNoPaymentDue
		}
		return openBookingOrder(ctx, prop, hold, settings.PaymentMode)
	})
}

func acceptBookingPrice(ctx context.Context, prop *models.Property, settings models.BookingWebsiteSetting, hold *models.BookingHold, version string) error {
	extras, err := loadBookingUnits(ctx, *hold)
	if err != nil {
		return err
	}
	units := bookedBasket(*hold, extras)
	if err := lockBookingTypes(ctx, prop.ID, units, false); err != nil {
		return err
	}
	guest, err := decryptBookingGuest(ctx, *hold)
	if err != nil {
		return err
	}
	search := BookingSearch{Arrival: hold.ArrivalDate, Departure: hold.DepartureDate, Nationality: guest.Nationality}
	if hold.ConciergeQuoteID != nil {
		search.ChildAges, err = db.Select[int](ctx, `
			select age from concierge_quote_children c join concierge_quotes q on q.id = c.concierge_quote_id
			where q.property_id = ? and q.id = ? order by c.id`, hold.PropertyID, *hold.ConciergeQuoteID)
		if err != nil {
			return err
		}
	}
	quote, allocated, err := priceBookingBasket(ctx, prop, settings, search, units, hold.ID)
	if err != nil {
		return err
	}
	if version != quote.Digest {
		return &BookingPriceChanged{Quote: quote}
	}
	hold.Total, hold.DueNow, hold.QuoteVersion = quote.Total, quote.Deposit, quote.Digest
	hold.CancellationDays, hold.CancellationPercent = settings.CancellationDays, settings.CancellationPercent
	hold.CancellationPolicyID = nil
	if quote.Cancellation != nil {
		hold.CancellationPolicyID = &quote.Cancellation.ID
	}
	return saveBasketAcceptance(ctx, hold, extras, quote, allocated)
}

func openBookingOrder(ctx context.Context, prop *models.Property, hold models.BookingHold, mode models.GatewayMode) (ledger.CurlecOrderResult, error) {
	svc := services.From(ctx)
	gateway, _, _ := svc.CurlecFor(mode)
	if gateway == nil {
		return ledger.CurlecOrderResult{}, ledger.ErrCurlecNotConfigured
	}
	amountSen, err := ledger.DecimalToSen(hold.DueNow)
	if err != nil {
		return ledger.CurlecOrderResult{}, err
	}
	order, err := gateway.CreateOrder(ctx, curlec.CreateOrderInput{
		AmountSen: amountSen, Currency: prop.Currency, Receipt: fmt.Sprintf("hold-%d", hold.ID),
		Notes: map[string]string{"app": "roommah", "booking_hold_id": fmt.Sprint(hold.ID)},
	})
	if err != nil {
		return ledger.CurlecOrderResult{}, err
	}
	if strings.TrimSpace(order.ID) == "" {
		return ledger.CurlecOrderResult{}, errors.New("Curlec returned an empty order ID.")
	}
	account := strings.TrimSpace(svc.CurlecAccount)
	if account == "" {
		account = "primary"
	}
	gp := models.GatewayPayment{
		PropertyID: prop.ID, BookingHoldID: &hold.ID, GatewayAccount: account, Mode: string(mode),
		OrderID: order.ID, Amount: hold.DueNow, Status: models.GatewayPaymentCreated,
	}
	if err := model.Create(ctx, &gp); err != nil {
		return ledger.CurlecOrderResult{}, err
	}
	if err := core.LogActivity(ctx, &prop.ID, nil, "booking.payment_started", "gateway_payment", gp.ID, map[string]any{
		"actor": bookingHoldActor(hold), "mode": mode, "order_id": order.ID, "amount": gp.Amount.String(),
	}); err != nil {
		return ledger.CurlecOrderResult{}, err
	}
	return bookingCheckoutResult(ctx, prop, gp)
}

func bookingCheckoutResult(ctx context.Context, prop *models.Property, gp models.GatewayPayment) (ledger.CurlecOrderResult, error) {
	gateway, keyID, _ := services.From(ctx).CurlecFor(models.GatewayMode(gp.Mode))
	if gateway == nil {
		return ledger.CurlecOrderResult{}, ledger.ErrCurlecNotConfigured
	}
	amount, err := ledger.DecimalToSen(gp.Amount)
	if err != nil {
		return ledger.CurlecOrderResult{}, err
	}
	callback, err := urls.TemporarySignedRoute(ctx, "booking.payment.callback", 24*time.Hour, "code", prop.Code, "hold", *gp.BookingHoldID)
	if err != nil {
		return ledger.CurlecOrderResult{}, err
	}
	return ledger.CurlecOrderResult{
		OrderID: gp.OrderID, KeyID: keyID, Amount: gp.Amount.String(), AmountSen: amount,
		Currency: prop.Currency, Mode: gp.Mode, CallbackURL: callback,
	}, nil
}

func decryptBookingGuest(ctx context.Context, hold models.BookingHold) (BookingGuest, error) {
	if hold.GuestDetails == nil {
		return BookingGuest{}, ErrBookingHoldOpen
	}
	raw, err := crypt.DecryptString(ctx, *hold.GuestDetails)
	if err != nil {
		return BookingGuest{}, err
	}
	var guest BookingGuest
	err = json.Unmarshal([]byte(raw), &guest)
	return guest, err
}
