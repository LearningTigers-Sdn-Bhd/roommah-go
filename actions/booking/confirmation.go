package booking

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/urls"

	"app/actions/core"
	"app/actions/inventory"
	"app/actions/ledger"
	"app/models"
)

func ConfirmFreeBooking(ctx context.Context, prop *models.Property, hold models.BookingHold, version string) (models.BookingHold, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.BookingHold, error) {
		hold, err := lockBookingHold(ctx, hold)
		if err != nil || hold.Status == models.BookingConfirmed {
			return hold, err
		}
		if !hold.IsOpen(date.Now(ctx)) {
			return hold, ErrBookingHoldOpen
		}
		settings, err := settingsForBookingHold(ctx, prop, hold)
		if err != nil {
			return hold, err
		}
		hasOrder, err := db.SelectOne[bool](ctx, "select exists(select 1 from gateway_payments where property_id = ? and booking_hold_id = ?)", prop.ID, hold.ID)
		if err != nil {
			return hold, err
		}
		if hasOrder {
			return hold, ErrBookingPaymentRequired
		}
		if err := acceptBookingPrice(ctx, prop, settings, &hold, version); err != nil {
			return hold, err
		}
		if hold.Total.Sign() > 0 {
			return hold, ErrBookingPaymentRequired
		}
		stays, err := confirmAcceptedBookingTx(ctx, prop, &hold, false, false)
		if err != nil {
			return hold, err
		}
		if err := ledger.RecordBookingWebhook(ctx, prop, stays[0].Stay, models.WebhookBookingCreated); err != nil {
			return hold, err
		}
		return hold, sendDirectBookingConfirmation(ctx, prop, hold, stays[0].Stay)
	})
}

func SettleBookingPaymentTx(ctx context.Context, prop *models.Property, gp *models.GatewayPayment, paymentRef, payload string) error {
	if gp.Status == models.GatewayPaymentPaid {
		return nil
	}
	if err := ledger.EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
		return err
	}
	hold, err := lockBookingHold(ctx, models.BookingHold{ID: *gp.BookingHoldID, PropertyID: prop.ID})
	if err != nil {
		return err
	}
	if hold.StayID != nil {
		return errors.New("a second Curlec order was paid for this booking hold")
	}
	stays, err := confirmAcceptedBookingTx(ctx, prop, &hold, true, gp.Mode == string(models.GatewayTest))
	if err != nil {
		return err
	}
	payments, err := settleBookingBasketPayment(ctx, prop, gp, stays, paymentRef, payload)
	if err != nil {
		return err
	}
	if err := ledger.RecordBookingWebhook(ctx, prop, stays[0].Stay, models.WebhookBookingCreated); err != nil {
		return err
	}
	if stays[0].Stay.Overbooked {
		return refundLateBookingBasketTx(ctx, prop, hold, stays, payments, gp)
	}
	return sendDirectBookingConfirmation(ctx, prop, hold, stays[0].Stay)
}

func createDirectStay(ctx context.Context, prop *models.Property, hold models.BookingHold, unitID *int64, test bool) (models.Stay, error) {
	booker, err := decryptBookingGuest(ctx, hold)
	if err != nil {
		return models.Stay{}, err
	}
	guest, err := ledger.FindOrCreateGuest(ctx, prop.ID, booker.Name, &booker.Email, &booker.Phone, &booker.Nationality)
	if err != nil {
		return models.Stay{}, err
	}

	source, err := model.Query[models.BookingSource]().WhereEq("property_id", prop.ID).WhereEq("type", models.SourceBookingEngine).WhereNull("deleted_at").First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return models.Stay{}, err
	}
	var sourceID *int64
	if err == nil {
		sourceID = &source.ID
	}
	var quote inventory.StayQuote
	if err := json.Unmarshal([]byte(*hold.AcceptedNights), &quote); err != nil {
		return models.Stay{}, err
	}
	return ledger.InsertStayAndNights(ctx, prop, nil, models.UnitType{ID: hold.UnitTypeID}, unitID, models.RatePlan{ID: hold.RatePlanID}, guest, quote,
		ledger.CreateStayInput{
			BookingSourceID: sourceID, ArrivalDate: hold.ArrivalDate, DepartureDate: hold.DepartureDate,
			Adults: hold.Adults, Children: hold.Children, Notes: &booker.Requests, TestBooking: test,
		})
}

func BookingManageURL(ctx context.Context, prop *models.Property, holdID int64) (string, error) {
	return urls.TemporarySignedRoute(ctx, "booking.manage", 210*24*time.Hour, "code", prop.Code, "hold", holdID)
}

func sendDirectBookingConfirmation(ctx context.Context, prop *models.Property, hold models.BookingHold, stay models.Stay) error {
	link, err := BookingManageURL(ctx, prop, hold.ID)
	if err != nil {
		return err
	}
	var stayLink string
	if hold.ConciergeQuoteID != nil {
		stayLink, err = core.BuildGuestConciergeURL(ctx, prop, stay.ID)
		if err != nil {
			return err
		}
	}
	key := fmt.Sprintf("booking_confirmation:%d", stay.ID)
	if _, err := ledger.QueueGuestEmail(ctx, prop, nil, stay.ID, models.EmailBookingConfirmation, ledger.GuestEmailOptions{
		IdempotencyKey: &key, ActionLabel: "Manage your booking", ActionURL: link, BookingCode: stay.ShortCode, StayURL: stayLink,
	}); err != nil {
		return err
	}
	return core.NotifyOnlineBookingReceived(ctx, prop, stay)
}
