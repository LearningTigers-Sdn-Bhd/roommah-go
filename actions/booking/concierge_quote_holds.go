package booking

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

type ConciergeCheckout struct {
	Hold  models.BookingHold
	Token string
}

func HoldConciergeQuote(ctx context.Context, prop *models.Property, quote models.ConciergeQuote, guest BookingGuest, version, ip string) (ConciergeCheckout, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (ConciergeCheckout, error) {
		locked, err := db.SelectOne[models.Property](ctx, "select * from properties where id = ? for update", prop.ID)
		if err != nil {
			return ConciergeCheckout{}, err
		}
		quote, err := db.SelectOne[models.ConciergeQuote](ctx, "select * from concierge_quotes where property_id = ? and id = ? for update", prop.ID, quote.ID)
		if err != nil {
			return ConciergeCheckout{}, err
		}
		if checkout, err := CurrentConciergeCheckout(ctx, quote); err != nil || checkout.Hold.ID != 0 {
			return checkout, err
		}
		return newConciergeHold(ctx, &locked, quote, guest, version, ip)
	})
}

func newConciergeHold(ctx context.Context, prop *models.Property, quote models.ConciergeQuote, guest BookingGuest, version, ip string) (ConciergeCheckout, error) {
	if !date.Now(ctx).Before(quote.ExpiresAt) {
		return ConciergeCheckout{}, ErrConciergeQuoteExpired
	}
	settings, err := ConciergeBookingSettings(ctx, prop)
	if err != nil {
		return ConciergeCheckout{}, err
	}
	search, err := ConciergeQuoteSearch(ctx, quote)
	if err != nil {
		return ConciergeCheckout{}, err
	}
	if err := ValidateBookingSearch(ctx, prop, search); err != nil {
		return ConciergeCheckout{}, err
	}
	search.Nationality = guest.Nationality
	prior := int64(0)
	if quote.BookingHoldID != nil {
		prior = *quote.BookingHoldID
	}
	token := ConciergeHoldToken(ctx, quote, models.BookingHold{ConciergePriorHoldID: prior})
	hold, err := reserveBookingInventory(ctx, prop, settings, CreateBookingHoldInput{
		BookingSearch: search, Guest: guest, Version: version, IP: ip, Token: token,
		UnitTypeID: quote.UnitTypeID, RatePlanID: quote.RatePlanID, ConciergeQuoteID: &quote.ID, ConciergePriorHoldID: prior,
	})
	if err != nil {
		return ConciergeCheckout{}, err
	}
	// The hold token is derived from the quote and the previous hold ID, so it can be recovered after a reload.
	_, err = db.Exec(ctx, "update concierge_quotes set booking_hold_id = ? where property_id = ? and id = ?", hold.ID, prop.ID, quote.ID)
	return ConciergeCheckout{Hold: hold, Token: token}, err
}

func CurrentConciergeCheckout(ctx context.Context, quote models.ConciergeQuote) (ConciergeCheckout, error) {
	if quote.BookingHoldID == nil {
		return ConciergeCheckout{}, nil
	}
	hold, err := db.SelectOne[models.BookingHold](ctx, "select * from booking_holds where property_id = ? and id = ?", quote.PropertyID, *quote.BookingHoldID)
	if err != nil {
		return ConciergeCheckout{}, err
	}
	if !hold.IsOpen(date.Now(ctx)) && hold.Status != models.BookingConfirmed {
		pending, err := db.SelectOne[bool](ctx, `
			select exists (select 1 from gateway_payments where property_id = ? and booking_hold_id = ? and status = 'created')
		`, quote.PropertyID, hold.ID)
		if err != nil || !pending {
			return ConciergeCheckout{}, err
		}
	}
	return ConciergeCheckout{Hold: hold, Token: ConciergeHoldToken(ctx, quote, hold)}, nil
}

func ConciergeHoldToken(ctx context.Context, quote models.ConciergeQuote, hold models.BookingHold) string {
	return BookingHoldToken(ctx, fmt.Sprintf("concierge:%d:%d:%s", quote.ID, hold.ConciergePriorHoldID, quote.Token))
}
