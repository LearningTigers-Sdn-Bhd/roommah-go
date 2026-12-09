package ledger

import (
	"context"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

// UpdateFacilityBooking changes a booking. The facility stays. A posted booking changes only its notes and children.
func UpdateFacilityBooking(ctx context.Context, prop *models.Property, actor *models.User, bookingID int64, input FacilityBookingInput) (models.FacilityBooking, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.FacilityBooking, error) {
		b, err := LockFacilityBooking(ctx, prop.ID, bookingID)
		if err != nil {
			return b, err
		}
		if b.Status == models.FacilityBookingCancelled {
			return b, errBookingCancelled
		}
		f, err := lockFacility(ctx, prop.ID, b.FacilityID)
		if err != nil {
			return b, err
		}
		posted, err := facilityBookingPosted(ctx, b)
		if err != nil {
			return b, err
		}
		if posted {
			return updatePostedFacilityBookingTx(ctx, prop, actor, f, b, input)
		}
		if f.ArchivedAt != nil && input.BookingDate != b.BookingDate {
			return b, errFacilityInactive(f.Name)
		}
		owner, err := lockFacilityBookingOwner(ctx, prop, b, f, input.ChargeTo)
		if err != nil {
			return b, err
		}
		before := b
		input.FacilityID = f.ID
		list, err := applyFacilityBookingInput(ctx, &b, owner, f, input, false)
		if err != nil {
			return before, err
		}
		b.UnitAmount = updatedUnitAmount(before, input, list)
		b.Notes = core.TrimOptional(input.Notes)
		if err := model.Save(ctx, &b); err != nil {
			return before, err
		}
		subject, subjectID := owner.subject()
		if err := logFacilityPriceChange(ctx, prop, actor, subject, subjectID, b, list); err != nil {
			return b, err
		}
		return b, core.LogActivity(ctx, new(prop.ID), actor, "facility_bookings.updated", subject, subjectID, map[string]any{
			"facility_booking_id": b.ID, "date": b.BookingDate.String(), "starts_at": b.StartsAt, "ends_at": b.EndsAt, "quantity": b.Quantity,
		})
	})
}

// updatedUnitAmount keeps the saved price unless staff send one, and takes the new list price when the kind of
// booking (private or shared) changes. A booking charged by hand keeps no price.
func updatedUnitAmount(before models.FacilityBooking, input FacilityBookingInput, list *numeric.Decimal) *numeric.Decimal {
	switch {
	case list == nil:
		return nil
	case input.UnitAmount != nil:
		return new(input.UnitAmount.Round(2))
	case before.Private != input.Private || before.UnitAmount == nil:
		return list
	default:
		return before.UnitAmount
	}
}

func updatePostedFacilityBookingTx(ctx context.Context, prop *models.Property, actor *models.User, f models.Facility, b models.FacilityBooking, input FacilityBookingInput) (models.FacilityBooking, error) {
	children := input.Children
	if f.BookedBy == models.FacilityByItem {
		children = 0
	}
	sameCharge := input.BookingDate == b.BookingDate && input.StartsAt == b.StartsAt && input.EndsAt == b.EndsAt &&
		input.Quantity == b.Quantity && input.Private == b.Private &&
		(input.UnitAmount == nil || (b.UnitAmount != nil && input.UnitAmount.Equal(*b.UnitAmount))) &&
		(input.ChargeTo == "" || input.ChargeTo == "f"+strconv.FormatInt(b.FolioID, 10))
	if !sameCharge {
		return b, errBookingPosted
	}
	if children < 0 || children > b.Quantity {
		return b, errChildrenOverQty
	}
	b.Notes, b.Children = core.TrimOptional(input.Notes), children
	if err := model.Save(ctx, &b); err != nil {
		return b, err
	}
	subject, subjectID := facilityBookingSubject(b)
	return b, core.LogActivity(ctx, new(prop.ID), actor, "facility_bookings.updated", subject, subjectID, map[string]any{
		"facility_booking_id": b.ID, "children": b.Children,
	})
}

func lockFacilityBookingOwner(ctx context.Context, prop *models.Property, b models.FacilityBooking, f models.Facility, chargeTo string) (facilityOwner, error) {
	if b.EventID != nil {
		return lockEventOwner(ctx, prop, *b.EventID)
	}
	if chargeTo == "" {
		chargeTo = "f" + strconv.FormatInt(b.FolioID, 10)
	}
	return lockStayOwner(ctx, prop, *b.StayID, f, chargeTo)
}

func LockFacilityBooking(ctx context.Context, propertyID, bookingID int64) (models.FacilityBooking, error) {
	return db.SelectOne[models.FacilityBooking](ctx, "select * from facility_bookings where property_id = ? and id = ? for update", propertyID, bookingID)
}

func facilityBookingPosted(ctx context.Context, b models.FacilityBooking) (bool, error) {
	return db.SelectOne[bool](ctx, "select exists(select 1 from folio_lines where idempotency_key = ?)", b.PostingKey())
}

func facilityBookingSubject(b models.FacilityBooking) (string, int64) {
	if b.EventID != nil {
		return "event", *b.EventID
	}
	return "stay", *b.StayID
}
