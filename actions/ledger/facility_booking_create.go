package ledger

import (
	"context"
	"regexp"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

var facilityClock = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)

// FacilityBookingInput is one booking from the Book Sheet. UnitAmount nil means the list price.
// ChargeTo is used for a stay only; see stayChargeToFolio.
type FacilityBookingInput struct {
	FacilityID  int64
	BookingDate date.Date
	StartsAt    string
	EndsAt      string
	Quantity    int
	Children    int
	Private     bool
	UnitAmount  *numeric.Decimal
	Notes       *string
	ChargeTo    string
}

func BookFacilityForEvent(ctx context.Context, prop *models.Property, actor *models.User, eventID int64, input FacilityBookingInput) (models.FacilityBooking, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.FacilityBooking, error) {
		owner, err := lockEventOwner(ctx, prop, eventID)
		if err != nil {
			return models.FacilityBooking{}, err
		}
		f, err := lockFacility(ctx, prop.ID, input.FacilityID)
		if err != nil {
			return models.FacilityBooking{}, err
		}
		return createFacilityBookingTx(ctx, prop, actor, owner, f, input)
	})
}

func BookFacilityForStay(ctx context.Context, prop *models.Property, actor *models.User, stayID int64, input FacilityBookingInput) (models.FacilityBooking, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.FacilityBooking, error) {
		f, err := lockFacility(ctx, prop.ID, input.FacilityID)
		if err != nil {
			return models.FacilityBooking{}, err
		}
		owner, err := lockStayOwner(ctx, prop, stayID, f, input.ChargeTo)
		if err != nil {
			return models.FacilityBooking{}, err
		}
		return createFacilityBookingTx(ctx, prop, actor, owner, f, input)
	})
}

func lockFacility(ctx context.Context, propertyID, facilityID int64) (models.Facility, error) {
	f, err := db.SelectOne[models.Facility](ctx, "select * from facilities where property_id = ? and id = ? for update", propertyID, facilityID)
	if db.IsNotFound(err) {
		return f, errFacilityNotFound
	}
	return f, err
}

func createFacilityBookingTx(ctx context.Context, prop *models.Property, actor *models.User, owner facilityOwner, f models.Facility, input FacilityBookingInput) (models.FacilityBooking, error) {
	if !f.Active {
		return models.FacilityBooking{}, errFacilityInactive(f.Name)
	}
	booking := models.FacilityBooking{
		PropertyID: prop.ID, FacilityID: f.ID, EventID: owner.EventID, StayID: owner.StayID, FolioID: owner.Folio.ID,
		Status: owner.bookingStatus(), Notes: core.TrimOptional(input.Notes), CreatedBy: actorID(actor),
	}
	list, err := applyFacilityBookingInput(ctx, &booking, owner, f, input, true)
	if err != nil {
		return models.FacilityBooking{}, err
	}
	if err := model.Create(ctx, &booking); err != nil {
		return models.FacilityBooking{}, err
	}
	subject, subjectID := owner.subject()
	if err := logFacilityPriceChange(ctx, prop, actor, subject, subjectID, booking, list); err != nil {
		return models.FacilityBooking{}, err
	}
	return booking, core.LogActivity(ctx, new(prop.ID), actor, "facility_bookings.booked", subject, subjectID, map[string]any{
		"facility_booking_id": booking.ID, "facility": f.Name, "date": booking.BookingDate.String(),
		"starts_at": booking.StartsAt, "ends_at": booking.EndsAt, "quantity": booking.Quantity,
	})
}

// applyFacilityBookingInput checks the input against the facility and the owner, sets the booking's fields, and
// returns the list price. A booking's own row is left out of the clash check.
func applyFacilityBookingInput(ctx context.Context, b *models.FacilityBooking, owner facilityOwner, f models.Facility, input FacilityBookingInput, priced bool) (*numeric.Decimal, error) {
	from, to := strings.TrimSpace(input.StartsAt), strings.TrimSpace(input.EndsAt)
	if !facilityClock.MatchString(from) || !facilityClock.MatchString(to) || to <= from || input.Quantity < 1 {
		return nil, errBookingTimes
	}
	children := input.Children
	if f.BookedBy == models.FacilityByItem {
		children = 0
	}
	if children < 0 || children > input.Quantity {
		return nil, errChildrenOverQty
	}
	if owner.Event != nil && (input.BookingDate.Before(owner.Event.StartsOn) || input.BookingDate.After(owner.Event.EndsOn)) {
		return nil, errBookingOutsideEvent
	}
	if err := requireFacilitySession(ctx, f, from, to); err != nil {
		return nil, err
	}
	if input.Private && f.PrivateAmount == nil {
		return nil, errPrivateNotOffered(f.Name)
	}
	if owner.Folio.Status != models.FolioOpen {
		return nil, errFacilityFolioClosed
	}
	if b.Status == models.FacilityBookingConfirmed {
		fits, err := facilityFits(ctx, f, input.BookingDate, from, to, input.Quantity, input.Private, b.ID)
		if err != nil {
			return nil, err
		}
		if !fits {
			return nil, errFacilityFull(f.Name)
		}
	}
	list, err := facilityListPrice(ctx, f, input.Private)
	if err != nil {
		return nil, err
	}
	if priced {
		b.UnitAmount = list
		if list != nil && input.UnitAmount != nil {
			b.UnitAmount = new(input.UnitAmount.Round(2))
		}
	}
	b.BookingDate, b.StartsAt, b.EndsAt, b.Quantity, b.Children, b.Private = input.BookingDate, from, to, input.Quantity, children, input.Private
	b.FolioID = owner.Folio.ID
	return list, nil
}

// facilityListPrice is the charge item's amount, or the private price for a private booking. Nil when charged by hand.
func facilityListPrice(ctx context.Context, f models.Facility, private bool) (*numeric.Decimal, error) {
	amount, err := db.SelectOne[*numeric.Decimal](ctx, "select default_amount from charge_items where id = ? and property_id = ?", f.ChargeItemID, f.PropertyID)
	if err != nil || amount == nil {
		return nil, err
	}
	if private {
		return f.PrivateAmount, nil
	}
	return amount, nil
}

func requireFacilitySession(ctx context.Context, f models.Facility, from, to string) error {
	type counts struct{ Sessions, Matches int }
	c, err := db.SelectOne[counts](ctx, `select count(*) as sessions, count(*) filter (where starts_at = ? and ends_at = ?) as matches
		from facility_sessions where facility_id = ?`, from, to, f.ID)
	if err != nil {
		return err
	}
	if c.Sessions > 0 && c.Matches == 0 {
		return errSessionNotFound(f.Name)
	}
	return nil
}

func logFacilityPriceChange(ctx context.Context, prop *models.Property, actor *models.User, subject string, subjectID int64, b models.FacilityBooking, list *numeric.Decimal) error {
	if list == nil || b.UnitAmount == nil || b.UnitAmount.Equal(list.Round(2)) {
		return nil
	}
	return core.LogActivity(ctx, new(prop.ID), actor, "facility_bookings.price_changed", subject, subjectID, map[string]any{
		"facility_booking_id": b.ID, "list_price": list.Round(2).String(), "price": b.UnitAmount.String(),
	})
}
