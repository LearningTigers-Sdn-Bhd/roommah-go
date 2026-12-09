package ledger

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

// PostFacilityBooking posts one booking now (Post now). It is idempotent by the booking's key: a second post refuses.
func PostFacilityBooking(ctx context.Context, prop *models.Property, actor *models.User, bookingID int64) ([]models.FolioLine, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) ([]models.FolioLine, error) {
		if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
			return nil, err
		}
		b, err := LockFacilityBooking(ctx, prop.ID, bookingID)
		if err != nil {
			return nil, err
		}
		return postFacilityBookingTx(ctx, prop, actor, b)
	})
}

func postFacilityBookingTx(ctx context.Context, prop *models.Property, actor *models.User, b models.FacilityBooking) ([]models.FolioLine, error) {
	switch b.Status {
	case models.FacilityBookingCancelled:
		return nil, errBookingCancelled
	case models.FacilityBookingTentative:
		return nil, errBookingTentative
	}
	f, err := model.Query[models.Facility]().WhereEq("id", b.FacilityID).WhereEq("property_id", prop.ID).First(ctx)
	if err != nil {
		return nil, err
	}
	if b.UnitAmount == nil {
		return nil, errChargedByHand(f.Name)
	}
	if posted, err := facilityBookingPosted(ctx, b); err != nil || posted {
		if err == nil {
			err = errBookingAlreadyOn
		}
		return nil, err
	}
	folio, err := db.SelectOne[models.Folio](ctx, "select * from folios where property_id = ? and id = ? for update", prop.ID, b.FolioID)
	if err != nil {
		return nil, err
	}
	if folio.Status != models.FolioOpen {
		return nil, errFacilityFolioClosed
	}
	charge, _, err := facilityChargeFor(ctx, prop, f, b, folio, true)
	if err != nil {
		return nil, err
	}
	item, err := model.Query[models.ChargeItem]().WhereEq("id", f.ChargeItemID).WhereEq("property_id", prop.ID).First(ctx)
	if err != nil {
		return nil, err
	}
	serviceDate := b.BookingDate
	if serviceDate.After(prop.BusinessDate) {
		serviceDate = prop.BusinessDate
	}
	source := models.FacilityBookingSource
	lines, err := writeFolioChargeLinesWithMeta(ctx, prop, actor, folio.ID, &source, &b.ID, &item,
		facilityLineDescription(f, b, prop.BusinessDate), charge.Quantity, charge.UnitAmount, serviceDate, b.PostingKey(), charge.taxes, nil, false)
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(ctx, `update night_audit_exceptions set resolved_at = now(), resolved_by = ?, updated_at = now()
		where property_id = ? and facility_booking_id = ? and resolved_at is null`, actorID(actor), prop.ID, b.ID); err != nil {
		return nil, err
	}
	return lines, core.LogActivity(ctx, new(prop.ID), actor, "folio.charge_posted", "folio", folio.ID, map[string]any{
		"facility_booking_id": b.ID, "description": lines[0].Description, "quantity": charge.Quantity, "unit_amount": charge.UnitAmount.String(),
	})
}

const facilityAuditStep = "post_facility_charges"

// runPostFacilityChargesStep posts every Confirmed booking with a price dated on or before the business date that has
// no line. Each booking is its own transaction. Tentative bookings and closed folios become facility exceptions.
func runPostFacilityChargesStep(ctx context.Context, prop *models.Property, auditID int64, day date.Date) (int, error) {
	if done, _, failed, err := auditStepCompleted(ctx, auditID, facilityAuditStep); err != nil || done {
		return failed, err
	}
	if on, err := facilitiesOn(ctx, prop); err != nil || !on {
		return 0, err
	}
	if err := resetStepExceptions(ctx, auditID, facilityAuditStep); err != nil {
		return 0, err
	}
	ids, err := db.Select[int64](ctx, `
		select b.id from facility_bookings b
		where b.property_id = ? and b.booking_date <= ? and b.status in ('confirmed', 'tentative') and b.unit_amount is not null
			and not exists (select 1 from folio_lines l where l.idempotency_key = 'facility:' || b.id)
		order by b.booking_date, b.id`, prop.ID, day)
	if err != nil {
		return 0, err
	}
	failed := 0
	for _, id := range ids {
		err := db.Transaction(ctx, func(ctx context.Context) error {
			b, err := LockFacilityBooking(ctx, prop.ID, id)
			if err != nil {
				return err
			}
			_, err = postFacilityBookingTx(ctx, prop, nil, b)
			return err
		})
		if err != nil && FacilityRefusalCode(err) == "" {
			return failed, err
		}
		if err != nil {
			failed++
			if err := createFacilityAuditException(ctx, prop.ID, auditID, id, err.Error()); err != nil {
				return failed, err
			}
		}
	}
	return failed, upsertAuditStep(ctx, prop.ID, auditID, facilityAuditStep, len(ids)-failed, failed)
}

func createFacilityAuditException(ctx context.Context, propertyID, auditID, bookingID int64, message string) error {
	_, err := db.Exec(ctx, `insert into night_audit_exceptions (property_id, night_audit_id, step, stay_id, facility_booking_id, type, message)
		select ?, ?, ?, stay_id, id, 'facility', ? from facility_bookings where id = ?`, propertyID, auditID, facilityAuditStep, message, bookingID)
	return err
}
