package booking

import (
	"context"

	"app/models"
)

func PriceHeldConciergeQuote(ctx context.Context, prop *models.Property, quote models.ConciergeQuote, hold models.BookingHold) (BookingQuote, BookingSearch, error) {
	settings, err := ConciergeBookingSettings(ctx, prop)
	if err != nil {
		return BookingQuote{}, BookingSearch{}, err
	}
	search, err := ConciergeQuoteSearch(ctx, quote)
	if err != nil {
		return BookingQuote{}, BookingSearch{}, err
	}
	guest, err := decryptBookingGuest(ctx, hold)
	if err != nil {
		return BookingQuote{}, BookingSearch{}, err
	}
	search.Nationality = guest.Nationality
	price, _, err := priceBookingBasket(ctx, prop, settings, search, bookedBasket(hold, nil), hold.ID)
	return price, search, err
}
