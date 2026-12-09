package booking

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/actions/core"
	"app/models"
)

var (
	ErrConciergeQuoteInCheckout = errors.New("Someone is already checking out this quote. Ask for a new quote in the chat.")
	ErrConciergeQuoteBooked     = errors.New("This quote is booked. We sent the stay link to the booker's email.")
)

type ConciergeCheckout struct {
	Hold          models.BookingHold
	Token         string
	BrowserSecret string
}

func HoldConciergeQuote(ctx context.Context, prop *models.Property, quote models.ConciergeQuote, guest BookingGuest, version, ip, secret string) (ConciergeCheckout, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (ConciergeCheckout, error) {
		locked, err := db.SelectOne[models.Property](ctx, "select * from properties where id = ? for update", prop.ID)
		if err != nil {
			return ConciergeCheckout{}, err
		}
		quote, err := db.SelectOne[models.ConciergeQuote](ctx, "select * from concierge_quotes where property_id = ? and id = ? for update", prop.ID, quote.ID)
		if err != nil {
			return ConciergeCheckout{}, err
		}
		if checkout, err := CurrentConciergeCheckout(ctx, quote, secret); err != nil || checkout.Hold.ID != 0 {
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
	secret := core.RandomHexToken(32)
	digest := bookingDigest(secret)
	token := conciergeHoldToken(ctx, quote, secret)
	hold, err := reserveBookingInventory(ctx, prop, settings, CreateBookingHoldInput{
		BookingSearch: search, Guest: guest, Version: version, IP: ip, Token: token,
		UnitTypeID: quote.UnitTypeID, RatePlanID: quote.RatePlanID, ConciergeQuoteID: &quote.ID,
		ConciergePriorHoldID: prior, CheckoutSecretDigest: &digest,
	})
	if err != nil {
		return ConciergeCheckout{}, err
	}
	_, err = db.Exec(ctx, "update concierge_quotes set booking_hold_id = ? where property_id = ? and id = ?", hold.ID, prop.ID, quote.ID)
	return ConciergeCheckout{Hold: hold, Token: token, BrowserSecret: secret}, err
}

func CurrentConciergeCheckout(ctx context.Context, quote models.ConciergeQuote, secret string) (ConciergeCheckout, error) {
	if quote.BookingHoldID == nil {
		return ConciergeCheckout{}, nil
	}
	hold, err := db.SelectOne[models.BookingHold](ctx, "select * from booking_holds where property_id = ? and id = ?", quote.PropertyID, *quote.BookingHoldID)
	if err != nil {
		return ConciergeCheckout{}, err
	}
	if hold.Status == models.BookingConfirmed {
		return ConciergeCheckout{}, ErrConciergeQuoteBooked
	}
	if !hold.IsOpen(date.Now(ctx)) {
		pending, err := db.SelectOne[bool](ctx, `
			select exists (select 1 from gateway_payments where property_id = ? and booking_hold_id = ? and status = 'created')
		`, quote.PropertyID, hold.ID)
		if err != nil || !pending {
			return ConciergeCheckout{}, err
		}
	}
	if !OwnsConciergeHold(hold, secret) {
		return ConciergeCheckout{}, ErrConciergeQuoteInCheckout
	}
	return ConciergeCheckout{Hold: hold, Token: conciergeHoldToken(ctx, quote, secret)}, nil
}

func OwnsConciergeHold(hold models.BookingHold, secret string) bool {
	return secret != "" && hold.CheckoutSecretDigest != nil &&
		subtle.ConstantTimeCompare([]byte(*hold.CheckoutSecretDigest), []byte(bookingDigest(secret))) == 1
}

func conciergeHoldToken(ctx context.Context, quote models.ConciergeQuote, secret string) string {
	return BookingHoldToken(ctx, fmt.Sprintf("concierge:%d:%s", quote.ID, secret))
}
