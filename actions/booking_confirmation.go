package actions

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
		settings, err := OnlineBookingWebsite(ctx, prop)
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
		stay, err := confirmAcceptedBookingTx(ctx, prop, &hold, false, false)
		if err != nil {
			return hold, err
		}
		return hold, sendDirectBookingConfirmation(ctx, prop, hold, stay)
	})
}

func settleBookingPaymentTx(ctx context.Context, prop *models.Property, gp *models.GatewayPayment, paymentRef, payload string) error {
	if gp.Status == models.GatewayPaymentPaid {
		return nil
	}
	if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
		return err
	}
	hold, err := lockBookingHold(ctx, models.BookingHold{ID: *gp.BookingHoldID, PropertyID: prop.ID})
	if err != nil {
		return err
	}
	if hold.StayID != nil {
		return errors.New("a second Curlec order was paid for this booking hold")
	}
	stay, err := confirmAcceptedBookingTx(ctx, prop, &hold, true, gp.Mode == string(models.GatewayTest))
	if err != nil {
		return err
	}
	gp.StayID = &stay.ID
	if err := settleCurlecOrderPaidTx(ctx, gp, paymentRef, payload); err != nil {
		return err
	}
	if stay.Overbooked {
		return refundLateBookingTx(ctx, prop, hold, stay, gp)
	}
	return sendDirectBookingConfirmation(ctx, prop, hold, stay)
}

func confirmAcceptedBookingTx(ctx context.Context, prop *models.Property, hold *models.BookingHold, paid, test bool) (models.Stay, error) {
	if _, err := db.SelectOne[int64](ctx, "select id from unit_types where property_id = ? and id = ? for update", prop.ID, hold.UnitTypeID); err != nil {
		return models.Stay{}, err
	}
	if hold.AcceptedNights == nil {
		return models.Stay{}, errors.New("booking has no accepted nightly prices")
	}
	hold.Status = models.BookingExpired
	if err := model.Save(ctx, hold); err != nil {
		return models.Stay{}, err
	}
	units, err := FreeUnits(ctx, prop.ID, hold.UnitTypeID, hold.ArrivalDate, hold.DepartureDate)
	if err != nil {
		return models.Stay{}, err
	}
	var unitID *int64
	if !hold.ArrivalDate.Before(bookingToday(ctx, prop.ID)) {
		unitID = chooseBookingUnit(units, hold.UnitID)
	}
	if unitID == nil && !paid {
		return models.Stay{}, ErrNoAvailability
	}
	stay, err := createDirectStay(ctx, prop, *hold, unitID, test)
	if err != nil {
		return models.Stay{}, err
	}
	hold.Status, hold.StayID = models.BookingConfirmed, &stay.ID
	hold.GuestDetails, hold.GuestIPDigest = nil, nil
	if err := model.Save(ctx, hold); err != nil {
		return models.Stay{}, err
	}
	if err := logBookingHold(ctx, *hold, "booking.confirmed"); err != nil {
		return models.Stay{}, err
	}
	return stay, recordBookingARI(ctx, *hold)
}

func createDirectStay(ctx context.Context, prop *models.Property, hold models.BookingHold, unitID *int64, test bool) (models.Stay, error) {
	booker, err := decryptBookingGuest(ctx, hold)
	if err != nil {
		return models.Stay{}, err
	}
	guest, err := findOrCreateGuest(ctx, prop.ID, booker.Name, &booker.Email, &booker.Phone, &booker.Nationality)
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
	var quote StayQuote
	if err := json.Unmarshal([]byte(*hold.AcceptedNights), &quote); err != nil {
		return models.Stay{}, err
	}
	return insertStayAndNights(ctx, prop, nil, models.UnitType{ID: hold.UnitTypeID}, unitID, models.RatePlan{ID: hold.RatePlanID}, guest, quote,
		CreateStayInput{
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
	key := fmt.Sprintf("booking_confirmation:%d", stay.ID)
	if _, err := QueueGuestEmail(ctx, prop, nil, stay.ID, models.EmailBookingConfirmation, GuestEmailOptions{
		IdempotencyKey: &key, ActionLabel: "Manage your booking", ActionURL: link, BookingCode: stay.ShortCode,
	}); err != nil {
		return err
	}
	return NotifyBookingCreated(ctx, prop, nil, stay)
}
