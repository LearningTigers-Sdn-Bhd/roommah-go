package aiassistant

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/urls"

	"app/actions/booking"
	"app/models"
)

type QuoteLink struct {
	URL string
	ID  int64
}

type ReplyCard struct {
	Offer         booking.BookingQuote `json:"offer"`
	URL           string               `json:"url,omitempty"`
	CurrentChoice bool                 `json:"current_choice,omitempty"`
}

func ConciergeQuoteIssuer(prop *models.Property) QuoteIssuer {
	return func(ctx context.Context, thread models.AIThread, search booking.BookingSearch, price booking.BookingQuote) (QuoteLink, error) {
		quote, err := booking.CreateConciergeQuote(ctx, thread, search, price)
		if err != nil {
			return QuoteLink{}, err
		}
		link, err := urls.Route(ctx, "concierge.quotes.show", "code", prop.Code, "quote", quote.Token)
		return QuoteLink{URL: link, ID: quote.ID}, err
	}
}

func openQuoteCard(ctx context.Context, prop *models.Property, thread models.AIThread) ([]ReplyCard, error) {
	saved, err := booking.OpenConciergeQuote(ctx, thread)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	offer, err := db.SelectOne[booking.BookingQuote](ctx, `
		select u.name as unit_type, r.name as rate_plan, q.quoted_total as total
		from concierge_quotes q
		join unit_types u on u.property_id = q.property_id and u.id = q.unit_type_id
		join rate_plans r on r.property_id = q.property_id and r.id = q.rate_plan_id
		where q.property_id = ? and q.id = ?
	`, prop.ID, saved.ID)
	if err != nil {
		return nil, err
	}
	offer.Currency = prop.Currency
	link, err := urls.Route(ctx, "concierge.quotes.show", "code", prop.Code, "quote", saved.Token)
	return []ReplyCard{{Offer: offer, URL: link}}, err
}
