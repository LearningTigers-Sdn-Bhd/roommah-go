package booking

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/actions/inventory"
	"app/models"
)

var (
	ErrBookingHoldOpen  = errors.New("This hold has expired or already ended. Search for your dates again.")
	ErrBookingHoldLimit = errors.New("You have too many open holds. Release an existing hold or try again in a few minutes.")
)

type BookingPriceChanged struct{ Quote BookingQuote }

func (e *BookingPriceChanged) Error() string {
	return "Your quote has changed. Review and accept the new price before continuing."
}

type BookingGuest struct {
	Name        string `json:"name"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	Nationality string `json:"nationality"`
	Requests    string `json:"special_requests"`
}

type CreateBookingHoldInput struct {
	CheckoutSecretDigest *string
	ConciergePriorHoldID int64
	ConciergeQuoteID     *int64
	Lines                []BookingSelection
	BookingSearch
	Guest      BookingGuest
	UnitTypeID int64
	RatePlanID int64
	Version    string
	IP         string
	Token      string
	ClientID   *int64
	Replay     bool
}

func CreateBookingHold(ctx context.Context, prop *models.Property, input CreateBookingHoldInput) (models.BookingHold, error) {
	search := input.BookingSearch
	if len(input.Lines) != 0 {
		search.Adults, search.Children = 1, 0
	}
	if err := ValidateBookingSearch(ctx, prop, search); err != nil {
		return models.BookingHold{}, err
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (models.BookingHold, error) {
		locked, err := db.SelectOne[models.Property](ctx, "select * from properties where id = ? for update", prop.ID)
		if err != nil {
			return models.BookingHold{}, err
		}
		settings, err := OnlineBookingWebsite(ctx, &locked)
		if err != nil {
			return models.BookingHold{}, err
		}
		if input.Replay {
			existing, err := FindBookingHold(ctx, prop.ID, input.ClientID, input.Token)
			if !db.IsNotFound(err) {
				return existing, err
			}
		}
		return reserveBookingInventory(ctx, &locked, settings, input)
	})
}

func reserveBookingInventory(ctx context.Context, prop *models.Property, settings models.BookingWebsiteSetting, input CreateBookingHoldInput) (models.BookingHold, error) {
	selections := input.Lines
	if len(selections) == 0 {
		selections = []BookingSelection{{UnitTypeID: input.UnitTypeID, RatePlanID: input.RatePlanID, Adults: input.Adults, Children: input.Children}}
	}
	if len(selections) > maxBookingUnits {
		return models.BookingHold{}, ErrBookingBasket
	}
	units := make([]bookingBasketUnit, len(selections))
	for i, item := range selections {
		units[i].BookingSelection = item
	}
	if err := lockBookingTypes(ctx, prop.ID, units, false); err != nil {
		return models.BookingHold{}, err
	}
	quote, allocated, err := priceBookingBasket(ctx, prop, settings, input.BookingSearch, units, 0)
	if err != nil {
		return models.BookingHold{}, err
	}
	if quote.Digest != input.Version {
		return models.BookingHold{}, &BookingPriceChanged{Quote: quote}
	}
	ipDigest := bookingSecretDigest(ctx, fmt.Sprintf("%d:%s", prop.ID, input.IP))
	if err := checkBookingHoldLimits(ctx, prop.ID, ipDigest, len(allocated)); err != nil {
		return models.BookingHold{}, err
	}
	return writeBookingHold(ctx, prop, settings, input, quote, allocated, ipDigest)
}

func writeBookingHold(ctx context.Context, prop *models.Property, settings models.BookingWebsiteSetting, input CreateBookingHoldInput, quote BookingQuote, units []bookingBasketUnit, ipDigest string) (models.BookingHold, error) {
	raw, err := json.Marshal(input.Guest)
	if err != nil {
		return models.BookingHold{}, err
	}
	encrypted, err := crypt.EncryptString(ctx, string(raw))
	if err != nil {
		return models.BookingHold{}, err
	}
	unit := units[0]
	hold := models.BookingHold{
		PropertyID: prop.ID, ConciergeQuoteID: input.ConciergeQuoteID, ConciergePriorHoldID: input.ConciergePriorHoldID, UnitID: unit.UnitID, UnitTypeID: unit.UnitTypeID, RatePlanID: unit.RatePlanID,
		CheckoutSecretDigest: input.CheckoutSecretDigest,
		TokenDigest:          bookingDigest(input.Token), ClientID: input.ClientID,
		GuestDetails: &encrypted, GuestIPDigest: &ipDigest, Status: models.BookingHeld,
		ForeignGuest: input.Nationality != "" && input.Nationality != prop.CountryCode,
		ArrivalDate:  input.Arrival, DepartureDate: input.Departure, Adults: unit.Adults, Children: unit.Children,
		Total: quote.Total, DueNow: quote.Deposit, QuoteVersion: quote.Digest, ExpiresAt: date.Now(ctx).Add(20 * time.Minute),
		CancellationDays: settings.CancellationDays, CancellationPercent: settings.CancellationPercent,
	}
	if err := model.Create(ctx, &hold); err != nil {
		return models.BookingHold{}, err
	}
	for i, unit := range units[1:] {
		extra := models.BookingHoldUnit{
			BookingHoldID: hold.ID, PropertyID: hold.PropertyID, UnitID: unit.UnitID, UnitTypeID: unit.UnitTypeID,
			RatePlanID: unit.RatePlanID, Adults: unit.Adults, Children: unit.Children, Position: i + 1, Deposit: quote.Lines[i+1].Deposit,
		}
		if err := model.Create(ctx, &extra); err != nil {
			return models.BookingHold{}, err
		}
	}
	if err := logBookingHold(ctx, hold, "booking.hold_created"); err != nil {
		return models.BookingHold{}, err
	}
	return hold, recordBookingARI(ctx, hold)
}

func FindBookingHold(ctx context.Context, propertyID int64, clientID *int64, token string) (models.BookingHold, error) {
	query := model.Query[models.BookingHold]().WhereEq("property_id", propertyID).WhereEq("token_digest", bookingDigest(token))
	if clientID == nil {
		return query.WhereNull("client_id").First(ctx)
	}
	return query.WhereEq("client_id", *clientID).First(ctx)
}

func ReadBookingHold(ctx context.Context, hold models.BookingHold) models.BookingHold {
	if hold.Status == models.BookingHeld && !hold.IsOpen(date.Now(ctx)) {
		hold.Status = models.BookingExpired
	}
	return hold
}

func expireBookingHold(ctx context.Context, hold models.BookingHold, scheduled bool) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		locked, err := lockBookingHold(ctx, hold)
		if err != nil {
			return err
		}
		if locked.Status != models.BookingHeld || (scheduled && locked.IsOpen(date.Now(ctx))) {
			return nil
		}
		locked.Status = models.BookingExpired
		if err := model.Save(ctx, &locked); err != nil {
			return err
		}
		if err := logBookingHold(ctx, locked, "booking.hold_expired"); err != nil {
			return err
		}
		return recordBookingARI(ctx, locked)
	})
}

func ReleaseBookingHold(ctx context.Context, hold models.BookingHold) error {
	return expireBookingHold(ctx, hold, false)
}

func ExpireBookingHolds(ctx context.Context) error {
	holds, err := db.Select[models.BookingHold](ctx, `
		select * from booking_holds where status = 'held' and expires_at <= ?
		order by expires_at, id limit 200
	`, date.Now(ctx))
	if err != nil {
		return err
	}
	var failures []error
	for _, hold := range holds {
		failures = append(failures, expireBookingHold(ctx, hold, true))
	}
	_, purgeErr := db.Exec(ctx, `
		update booking_holds h set guest_details = null, guest_ip_digest = null
		where h.status = 'expired' and h.expires_at < ? and h.guest_details is not null
			and not exists(select 1 from gateway_payments gp where gp.property_id = h.property_id
				and gp.booking_hold_id = h.id and gp.status = 'created')
	`, date.Now(ctx).Add(-30*24*time.Hour))
	return errors.Join(append(failures, purgeErr)...)
}

func lockBookingHold(ctx context.Context, hold models.BookingHold) (models.BookingHold, error) {
	return db.SelectOne[models.BookingHold](ctx, "select * from booking_holds where property_id = ? and id = ? for update", hold.PropertyID, hold.ID)
}

func recordBookingARI(ctx context.Context, hold models.BookingHold) error {
	extras, err := loadBookingUnits(ctx, hold)
	if err != nil {
		return err
	}
	seen := make(map[int64]bool)
	for _, unit := range bookedBasket(hold, extras) {
		if seen[unit.UnitTypeID] {
			continue
		}
		seen[unit.UnitTypeID] = true
		if err := inventory.RecordChannelARIChange(ctx, hold.PropertyID, unit.UnitTypeID, nil, models.ARIKindAvailability,
			hold.ArrivalDate, hold.DepartureDate.AddDays(-1)); err != nil {
			return err
		}
	}
	return nil
}

func checkBookingHoldLimits(ctx context.Context, propertyID int64, ipDigest string, requestedUnits int) error {
	total, err := db.SelectOne[int](ctx, "select count(*) from units where property_id = ? and archived_at is null and status = 'available'", propertyID)
	if err != nil {
		return err
	}
	guests, err := db.Select[string](ctx, "select guest_ip_digest from booking_holds where property_id = ? and status = 'held' and expires_at > ?", propertyID, date.Now(ctx))
	if err != nil {
		return err
	}
	perIP := 0
	for _, hash := range guests {
		if hash == ipDigest {
			perIP++
		}
	}
	heldUnits, err := db.SelectOne[int](ctx, "select count(*) from booking_held_inventory where property_id = ? and status = 'held' and expires_at > ?",
		propertyID, date.Now(ctx))
	if err != nil {
		return err
	}
	if heldUnits+requestedUnits > max(2, (total+1)/2) || perIP >= 3 {
		return ErrBookingHoldLimit
	}
	return nil
}

func logBookingHold(ctx context.Context, hold models.BookingHold, event string) error {
	return core.LogActivity(ctx, &hold.PropertyID, nil, event, "booking_hold", hold.ID, map[string]any{
		"actor": bookingHoldActor(hold), "status": hold.Status, "total": hold.Total.String(),
	})
}

func BookingHoldToken(ctx context.Context, scope string) string {
	if scope == "" {
		return core.RandomHexToken(32)
	}
	return bookingSecretDigest(ctx, "hold:"+scope)
}

func bookingSecretDigest(ctx context.Context, value string) string {
	mac := hmac.New(sha256.New, []byte(config.From(ctx).App.Key))
	mac.Write([]byte(value))
	return hex.EncodeToString(mac.Sum(nil))
}

func bookingHoldActor(hold models.BookingHold) string {
	if hold.ClientID != nil {
		return "api client"
	}
	return "guest"
}
