package actions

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

	"app/models"
	"app/services"
)

var (
	ErrBookingPaymentRequired = errors.New("Complete payment in Curlec. The booking will confirm after the payment is verified.")
	ErrBookingNoPaymentDue    = errors.New("No payment is due. Confirm the booking to finish.")
)

func StartBookingPayment(ctx context.Context, prop *models.Property, hold models.BookingHold, version string) (CurlecOrderResult, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (CurlecOrderResult, error) {
		hold, err := lockBookingHold(ctx, hold)
		if err != nil {
			return CurlecOrderResult{}, err
		}
		if !hold.IsOpen(date.Now(ctx)) {
			return CurlecOrderResult{}, ErrBookingHoldOpen
		}
		if existing, err := model.Query[models.GatewayPayment]().WhereEq("property_id", prop.ID).
			WhereEq("booking_hold_id", hold.ID).WhereEq("status", models.GatewayPaymentCreated).First(ctx); err == nil {
			return bookingCheckoutResult(ctx, prop, existing)
		} else if !db.IsNotFound(err) {
			return CurlecOrderResult{}, err
		}
		settings, err := OnlineBookingWebsite(ctx, prop)
		if err != nil {
			return CurlecOrderResult{}, err
		}
		if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
			return CurlecOrderResult{}, err
		}
		if err := acceptBookingPrice(ctx, prop, settings, &hold, version); err != nil {
			return CurlecOrderResult{}, err
		}
		if hold.DueNow.Sign() <= 0 {
			return CurlecOrderResult{}, ErrBookingNoPaymentDue
		}
		return openBookingOrder(ctx, prop, hold, settings.PaymentMode)
	})
}

func acceptBookingPrice(ctx context.Context, prop *models.Property, settings models.BookingWebsiteSetting, hold *models.BookingHold, version string) error {
	kind, err := lockUnitType(ctx, prop.ID, hold.UnitTypeID)
	if err != nil {
		return err
	}
	units, err := freeUnitsExcludingHold(ctx, prop.ID, hold.UnitTypeID, hold.ArrivalDate, hold.DepartureDate, hold.ID)
	if err != nil {
		return err
	}
	nextUnitID := chooseBookingUnit(units, hold.UnitID)
	if nextUnitID == nil {
		return ErrNoAvailability
	}
	hold.UnitID = *nextUnitID
	guest, err := decryptBookingGuest(ctx, *hold)
	if err != nil {
		return err
	}
	quote, err := priceBooking(ctx, prop, settings, BookingSearch{
		Arrival: hold.ArrivalDate, Departure: hold.DepartureDate, Adults: hold.Adults, Children: hold.Children, Nationality: guest.Nationality,
	}, kind, hold.RatePlanID)
	if err != nil {
		return err
	}
	if version != quote.Digest {
		return &BookingPriceChanged{Quote: quote}
	}
	prices, err := json.Marshal(quote.nightPrices)
	if err != nil {
		return err
	}
	hold.Total, hold.DueNow, hold.QuoteVersion = quote.Total, quote.Deposit, quote.Digest
	hold.CancellationDays, hold.CancellationPercent = settings.CancellationDays, settings.CancellationPercent
	hold.AcceptedNights = new(string(prices))
	return model.Save(ctx, hold)
}

func openBookingOrder(ctx context.Context, prop *models.Property, hold models.BookingHold, mode models.GatewayMode) (CurlecOrderResult, error) {
	svc := services.From(ctx)
	gateway, _, _ := svc.CurlecFor(mode)
	if gateway == nil {
		return CurlecOrderResult{}, ErrCurlecNotConfigured
	}
	amountSen, err := decimalToSen(hold.DueNow)
	if err != nil {
		return CurlecOrderResult{}, err
	}
	order, err := gateway.CreateOrder(ctx, services.CurlecCreateOrderInput{
		AmountSen: amountSen, Currency: prop.Currency, Receipt: fmt.Sprintf("hold-%d", hold.ID),
		Notes: map[string]string{"app": "roommah", "booking_hold_id": fmt.Sprint(hold.ID)},
	})
	if err != nil {
		return CurlecOrderResult{}, err
	}
	if strings.TrimSpace(order.ID) == "" {
		return CurlecOrderResult{}, errors.New("Curlec returned an empty order ID.")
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
		return CurlecOrderResult{}, err
	}
	if err := LogActivity(ctx, &prop.ID, nil, "booking.payment_started", "gateway_payment", gp.ID, map[string]any{
		"actor": bookingHoldActor(hold), "mode": mode, "order_id": order.ID, "amount": gp.Amount.String(),
	}); err != nil {
		return CurlecOrderResult{}, err
	}
	return bookingCheckoutResult(ctx, prop, gp)
}

func bookingCheckoutResult(ctx context.Context, prop *models.Property, gp models.GatewayPayment) (CurlecOrderResult, error) {
	gateway, keyID, _ := services.From(ctx).CurlecFor(models.GatewayMode(gp.Mode))
	if gateway == nil {
		return CurlecOrderResult{}, ErrCurlecNotConfigured
	}
	amount, err := decimalToSen(gp.Amount)
	if err != nil {
		return CurlecOrderResult{}, err
	}
	callback, err := urls.TemporarySignedRoute(ctx, "booking.payment.callback", 24*time.Hour, "code", prop.Code, "hold", *gp.BookingHoldID)
	if err != nil {
		return CurlecOrderResult{}, err
	}
	return CurlecOrderResult{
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
