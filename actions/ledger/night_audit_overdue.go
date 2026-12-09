package ledger

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/actions/core"
	"app/actions/inventory"
	"app/events"
	"app/models"
)

var ErrAuditExtensionUnavailable = errors.New("cannot extend the stay")

func runResolveOverdueDeparturesStep(ctx context.Context, prop *models.Property, auditID int64, bizDate date.Date) (int, int, error) {
	if done, p, f, err := auditStepCompleted(ctx, auditID, "resolve_overdue_departures"); err != nil || done {
		return p, f, err
	}
	if err := resetStepExceptions(ctx, auditID, "resolve_overdue_departures"); err != nil {
		return 0, 0, err
	}

	_, policy, err := loadAuditPolicies(ctx, prop.ID)
	if err != nil {
		return 0, 0, err
	}

	stays, err := db.Select[models.Stay](ctx, `
		select * from stays
		where property_id = ? and status = 'checked_in' and departure_date <= ?
		order by id asc
	`, prop.ID, bizDate)
	if err != nil {
		return 0, 0, err
	}

	processed, failed := 0, 0
	for _, s := range stays {
		if s.IsDayUse() {
			failed++
			if err := createAuditException(ctx, prop.ID, auditID, "resolve_overdue_departures", s.ID, "day_use_not_extended", ErrDayUseNotExtended.Error()); err != nil {
				return processed, failed, err
			}
			continue
		}
		if policy == models.OverdueDepartureBlock {
			failed++
			_ = createAuditException(ctx, prop.ID, auditID, "resolve_overdue_departures", s.ID, "overdue_departure", "overdue_departure_blocked")
			continue
		}
		if s.DepartureDate.Before(bizDate) {
			failed++
			_ = createAuditException(ctx, prop.ID, auditID, "resolve_overdue_departures", s.ID, "overdue_departure", "departure_date_passed")
			continue
		}
		if err := extendOverdueStayOneNight(ctx, prop, s, bizDate); err != nil {
			failed++
			_ = createAuditException(ctx, prop.ID, auditID, "resolve_overdue_departures", s.ID, "overdue_departure", err.Error())
			continue
		}
		processed++
	}
	return processed, failed, upsertAuditStep(ctx, prop.ID, auditID, "resolve_overdue_departures", processed, failed)
}

func extendOverdueStayOneNight(ctx context.Context, prop *models.Property, stay models.Stay, bizDate date.Date) error {
	if err := extendOverdueStayOneNightTx(ctx, prop, nil, stay, bizDate); err != nil {
		return err
	}
	// The door code must cover the extra night, or the guest is locked out the next morning.
	return event.Dispatch(ctx, events.StayPasscodeSyncNeeded{PropertyID: prop.ID, StayID: stay.ID})
}

func extendOverdueStayOneNightTx(ctx context.Context, prop *models.Property, actor *models.User, stay models.Stay, bizDate date.Date) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		locked, err := LockStay(ctx, prop.ID, stay.ID)
		if err != nil {
			return err
		}
		if locked.IsDayUse() {
			return ErrDayUseNotExtended
		}
		nextDep := bizDate.AddDays(1)
		if !locked.DepartureDate.Before(nextDep) {
			return nil
		}

		if err := ensureStayFreeToExtend(ctx, prop.ID, locked, bizDate, nextDep); err != nil {
			return err
		}

		qn, err := overdueNightQuote(ctx, prop, locked, bizDate, nextDep)
		if err != nil {
			return err
		}

		if _, err := db.Exec(ctx, `
			insert into stay_nights (
				stay_id, unit_id, bed_id, rate_plan_id, date,
				base_amount, extra_amount, supplement_amount, discount_amount, amount
			) values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			on conflict (stay_id, date) do nothing
		`, locked.ID, locked.UnitID, locked.BedID, locked.RatePlanID, bizDate,
			qn.BaseAmount, qn.ExtraAmount, qn.SupplementAmount, qn.DiscountAmount, qn.Amount); err != nil {
			return err
		}

		locked.DepartureDate = nextDep
		if err := model.Save(ctx, &locked); err != nil {
			return err
		}
		if err := RecordBookingWebhook(ctx, prop, locked, models.WebhookBookingUpdated); err != nil {
			return err
		}
		activity := "reservation.extended_by_audit"
		if actor != nil {
			activity = "reservation.extended_from_readiness"
		}
		return core.LogActivity(ctx, new(prop.ID), actor, activity, "stay", locked.ID, map[string]any{
			"reference": locked.Reference, "new_departure_date": nextDep.String(),
		})
	})
}

func ensureStayFreeToExtend(ctx context.Context, propertyID int64, locked models.Stay, bizDate, nextDep date.Date) error {
	if _, err := LockUnitType(ctx, propertyID, locked.UnitTypeID); err != nil {
		return err
	}
	if locked.UnitID == nil && locked.BedID == nil {
		return fmt.Errorf("%w: assign a unit or bed for %s first", ErrAuditExtensionUnavailable, bizDate.String())
	}
	var free bool
	var err error
	if locked.BedID != nil {
		free, err = inventory.IsBedFree(ctx, propertyID, *locked.BedID, bizDate, nextDep)
	} else {
		free, err = inventory.IsUnitFree(ctx, propertyID, *locked.UnitID, bizDate, nextDep)
	}
	if err != nil {
		return err
	}
	if !free {
		return fmt.Errorf("%w: the unit or bed is unavailable on %s", ErrAuditExtensionUnavailable, bizDate.String())
	}
	return nil
}

func overdueNightQuote(ctx context.Context, prop *models.Property, locked models.Stay, bizDate, nextDep date.Date) (inventory.QuotedNight, error) {
	plan, err := model.Find[models.RatePlan](ctx, locked.RatePlanID)
	if err != nil {
		return inventory.QuotedNight{}, err
	}
	ut, err := model.Find[models.UnitType](ctx, locked.UnitTypeID)
	if err != nil {
		return inventory.QuotedNight{}, err
	}
	if locked.FreeStayKind == models.StayOwnerUse {
		if err := ValidateStayOwner(ctx, prop.ID, locked.UnitID, locked.OwnerUseOwnerID, bizDate, nextDep); err != nil {
			return inventory.QuotedNight{}, err
		}
	}
	plan.IsComplimentary = locked.IsFree()
	ages, err := StayChildAges(ctx, prop.ID, locked.ID)
	if err != nil {
		return inventory.QuotedNight{}, err
	}
	quote, err := inventory.QuoteStay(ctx, plan, ut, bizDate, nextDep, locked.Adults, locked.Children, ages...)
	if err != nil {
		return inventory.QuotedNight{}, err
	}
	if len(quote.Nights) == 0 {
		return inventory.QuotedNight{}, fmt.Errorf("%w: no rate is available for %s", ErrAuditExtensionUnavailable, bizDate.String())
	}
	return quote.Nights[0], nil
}
