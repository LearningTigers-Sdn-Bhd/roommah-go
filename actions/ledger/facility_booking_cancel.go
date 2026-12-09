package ledger

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

// CancelFacilityBooking cancels one booking. A posted line is reversed first; a closed folio refuses.
func CancelFacilityBooking(ctx context.Context, prop *models.Property, actor *models.User, bookingID int64) (models.FacilityBooking, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.FacilityBooking, error) {
		b, err := LockFacilityBooking(ctx, prop.ID, bookingID)
		if err != nil {
			return b, err
		}
		if b.Status == models.FacilityBookingCancelled {
			return b, errBookingCancelled
		}
		return b, cancelFacilityBookingTx(ctx, prop, actor, &b, true)
	})
}

// cancelFacilityBookingTx reverses the booking's posted line on an open folio and cancels it. With strict false (an
// event or stay that ended) a line on a closed folio stays for staff to correct, so the cancel never blocks.
func cancelFacilityBookingTx(ctx context.Context, prop *models.Property, actor *models.User, b *models.FacilityBooking, strict bool) error {
	line, err := model.Query[models.FolioLine]().WhereEq("idempotency_key", b.PostingKey()).First(ctx)
	switch {
	case db.IsNotFound(err):
	case err != nil:
		return err
	default:
		folio, err := db.SelectOne[models.Folio](ctx, "select * from folios where property_id = ? and id = ? for update", prop.ID, line.FolioID)
		if err != nil {
			return err
		}
		reversed, err := db.SelectOne[bool](ctx, "select exists(select 1 from folio_lines where reversal_of_id = ?)", line.ID)
		if err != nil {
			return err
		}
		if folio.Status != models.FolioOpen && strict {
			return errFacilityFolioClosed
		}
		if folio.Status == models.FolioOpen && !reversed {
			if strict {
				if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
					return err
				}
			}
			if _, err := writeLineReversals(ctx, prop, actor, folio.ID, line); err != nil {
				return err
			}
		}
	}
	now := date.Now(ctx)
	b.Status, b.CancelledAt, b.CancelledBy = models.FacilityBookingCancelled, &now, actorID(actor)
	if err := model.Save(ctx, b); err != nil {
		return err
	}
	subject, subjectID := facilityBookingSubject(*b)
	return core.LogActivity(ctx, new(prop.ID), actor, "facility_bookings.cancelled", subject, subjectID, map[string]any{"facility_booking_id": b.ID})
}

// cancelOwnerFacilityBookingsTx cancels every live booking of an event or a stay.
func cancelOwnerFacilityBookingsTx(ctx context.Context, prop *models.Property, actor *models.User, column string, ownerID int64) (int, error) {
	bookings, err := db.Select[models.FacilityBooking](ctx, "select * from facility_bookings where property_id = ? and "+column+" = ? and status <> 'cancelled' order by id for update",
		prop.ID, ownerID)
	if err != nil {
		return 0, err
	}
	for i := range bookings {
		if err := cancelFacilityBookingTx(ctx, prop, actor, &bookings[i], false); err != nil {
			return i, err
		}
	}
	return len(bookings), nil
}

// CancelEndedStayFacilityBookingsTx cancels a stay's bookings once it is cancelled or a no-show. The caller holds the
// stay lock inside its transaction.
func CancelEndedStayFacilityBookingsTx(ctx context.Context, prop *models.Property, actor *models.User, stayID int64) error {
	_, err := cancelOwnerFacilityBookingsTx(ctx, prop, actor, "stay_id", stayID)
	return err
}
