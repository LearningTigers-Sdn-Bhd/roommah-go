package booking

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

var ErrConciergeQuoteExpired = errors.New("This quote has expired. Ask for a new quote in the chat.")

func CreateConciergeQuote(ctx context.Context, thread models.AIThread, search BookingSearch, price BookingQuote) (models.ConciergeQuote, error) {
	var secret [32]byte
	rand.Read(secret[:])
	quote := models.ConciergeQuote{
		PropertyID: thread.PropertyID, AIThreadID: thread.ID, Token: base64.RawURLEncoding.EncodeToString(secret[:]),
		UnitTypeID: price.UnitTypeID, RatePlanID: price.RatePlanID, ArrivalDate: search.Arrival, DepartureDate: search.Departure,
		Adults: search.Adults, QuotedTotal: price.Total, ExpiresAt: date.Now(ctx).Add(24 * time.Hour),
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (models.ConciergeQuote, error) {
		if err := model.Create(ctx, &quote); err != nil {
			return quote, err
		}
		for _, age := range search.ChildAges {
			if _, err := db.Exec(ctx, "insert into concierge_quote_children (concierge_quote_id, age) values (?, ?)", quote.ID, age); err != nil {
				return quote, err
			}
		}
		return quote, nil
	})
}

func LinkConciergeQuoteTx(ctx context.Context, quoteID int64, turn models.AITurn) error {
	_, err := db.Exec(ctx, `
		update concierge_quotes set ai_turn_id = ?
		where property_id = ? and ai_thread_id = ? and id = ?
	`, turn.ID, turn.PropertyID, turn.AIThreadID, quoteID)
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `
		update concierge_quotes q set expires_at = ?
		where property_id = ? and ai_thread_id = ? and id < ? and expires_at > ?
			and not exists (select 1 from booking_holds h where h.property_id = q.property_id and h.id = q.booking_hold_id
				and (h.status = 'confirmed' or (h.status = 'held' and h.expires_at > ?)))
	`, turn.CreatedAt, turn.PropertyID, turn.AIThreadID, quoteID, turn.CreatedAt, turn.CreatedAt)
	return err
}

func FindConciergeQuote(ctx context.Context, propertyID int64, token string) (models.ConciergeQuote, error) {
	return model.Query[models.ConciergeQuote]().WhereEq("property_id", propertyID).WhereEq("token", token).
		WhereNotNull("ai_turn_id").First(ctx)
}

func ConciergeQuoteSearch(ctx context.Context, quote models.ConciergeQuote) (BookingSearch, error) {
	ages, err := db.Select[int](ctx, "select c.age from concierge_quote_children c join concierge_quotes q on q.id = c.concierge_quote_id where q.property_id = ? and q.id = ? order by c.id", quote.PropertyID, quote.ID)
	return BookingSearch{Arrival: quote.ArrivalDate, Departure: quote.DepartureDate, Adults: quote.Adults,
		Children: len(ages), ChildAges: ages}, err
}

func ConciergeQuotePrice(ctx context.Context, prop *models.Property, quote models.ConciergeQuote) (BookingQuote, BookingSearch, error) {
	if !date.Now(ctx).Before(quote.ExpiresAt) {
		return BookingQuote{}, BookingSearch{}, ErrConciergeQuoteExpired
	}
	settings, err := ConciergeBookingSettings(ctx, prop)
	if err != nil {
		return BookingQuote{}, BookingSearch{}, err
	}
	search, err := ConciergeQuoteSearch(ctx, quote)
	if err != nil {
		return BookingQuote{}, BookingSearch{}, err
	}
	price, err := QuoteBooking(ctx, prop, settings, search, quote.UnitTypeID, quote.RatePlanID)
	return price, search, err
}

func ConciergeBookingSettings(ctx context.Context, prop *models.Property) (models.BookingWebsiteSetting, error) {
	if prop.Status != models.PropertyLive {
		return models.BookingWebsiteSetting{}, ErrBookingOffline
	}
	settings, err := LoadBookingWebsite(ctx, prop.ID)
	if err != nil {
		return settings, err
	}
	concierge, err := model.Query[models.PropertyConciergeSetting]().WhereEq("property_id", prop.ID).First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return settings, err
	}
	settings.DepositPercent = numeric.FromInt(100)
	settings.ConciergeSecurityDeposit = &concierge.SecurityDepositAmount
	settings.PaymentMode = models.GatewayLive
	if concierge.TestPaymentsEnabled {
		settings.PaymentMode = models.GatewayTest
	}
	return settings, nil
}

func settingsForBookingHold(ctx context.Context, prop *models.Property, hold models.BookingHold) (models.BookingWebsiteSetting, error) {
	if hold.ConciergeQuoteID != nil {
		return ConciergeBookingSettings(ctx, prop)
	}
	return OnlineBookingWebsite(ctx, prop)
}

func markAITurnBookedTx(ctx context.Context, hold models.BookingHold, stay models.Stay) error {
	if hold.ConciergeQuoteID == nil || stay.Overbooked {
		return nil
	}
	_, err := db.Exec(ctx, `
		update ai_turns t set outcome = ?, stay_id = ?
		from concierge_quotes q
		where t.property_id = ? and q.property_id = t.property_id and q.id = ?
			and q.booking_hold_id = ? and t.id = q.ai_turn_id and t.stay_id is null
	`, models.AIOutcomeBooked, stay.ID, hold.PropertyID, *hold.ConciergeQuoteID, hold.ID)
	return err
}

func OpenConciergeQuote(ctx context.Context, thread models.AIThread) (models.ConciergeQuote, error) {
	return db.SelectOne[models.ConciergeQuote](ctx, `
		select q.* from concierge_quotes q
		where q.property_id = ? and q.ai_thread_id = ? and q.ai_turn_id is not null and q.expires_at > ?
			and not exists (
				select 1 from booking_holds h where h.property_id = q.property_id and h.id = q.booking_hold_id
					and h.status = 'confirmed')
		order by q.id desc limit 1
	`, thread.PropertyID, thread.ID, date.Now(ctx))
}
