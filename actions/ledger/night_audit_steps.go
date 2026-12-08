package ledger

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/actions/core"
	"app/actions/housekeeping"
	"app/actions/inventory"
	"app/events"
	"app/models"
)

func auditStepCompleted(ctx context.Context, auditID int64, stepName string) (bool, int, int, error) {
	step, err := model.Query[models.NightAuditStep]().
		WhereEq("night_audit_id", auditID).WhereEq("step", stepName).First(ctx)
	if db.IsNotFound(err) {
		return false, 0, 0, nil
	}
	if err != nil {
		return false, 0, 0, err
	}
	return step.Status == models.AuditStepCompleted, step.ProcessedCount, step.FailedCount, nil
}

func upsertAuditStep(ctx context.Context, propertyID, auditID int64, stepName string, processed, failed int) error {
	_, err := db.Exec(ctx, `
		insert into night_audit_steps (
			property_id, night_audit_id, step, status, processed_count, failed_count,
			started_at, finished_at, created_at, updated_at
		) values (?, ?, ?, 'completed', ?, ?, now(), now(), now(), now())
		on conflict (night_audit_id, step) do update set
			status = 'completed',
			processed_count = excluded.processed_count,
			failed_count = excluded.failed_count,
			finished_at = now(),
			updated_at = now()
	`, propertyID, auditID, stepName, processed, failed)
	return err
}

func resetStepExceptions(ctx context.Context, auditID int64, stepName string) error {
	_, err := db.Exec(ctx, "delete from night_audit_exceptions where night_audit_id = ? and step = ?", auditID, stepName)
	return err
}

func loadAuditPolicies(ctx context.Context, propertyID int64) (models.MissedArrivalPolicy, models.OverdueDeparturePolicy, error) {
	setting, err := model.Query[models.PropertySetting]().WhereEq("property_id", propertyID).First(ctx)
	if db.IsNotFound(err) {
		return models.MissedArrivalKeepAsLateArrival, models.OverdueDepartureBlock, nil
	}
	if err != nil {
		return "", "", err
	}
	missed := setting.MissedArrivalPolicy
	if missed == "" {
		missed = models.MissedArrivalKeepAsLateArrival
	}
	overdue := setting.OverdueDeparturePolicy
	if overdue == "" {
		overdue = models.OverdueDepartureBlock
	}
	return missed, overdue, nil
}

func runResolveMissedArrivalsStep(ctx context.Context, prop *models.Property, auditID int64, bizDate date.Date) (int, int, error) {
	if done, p, f, err := auditStepCompleted(ctx, auditID, "resolve_missed_arrivals"); err != nil || done {
		return p, f, err
	}
	if err := resetStepExceptions(ctx, auditID, "resolve_missed_arrivals"); err != nil {
		return 0, 0, err
	}

	policy, _, err := loadAuditPolicies(ctx, prop.ID)
	if err != nil {
		return 0, 0, err
	}
	if policy != models.MissedArrivalMarkNoShow {
		return 0, 0, upsertAuditStep(ctx, prop.ID, auditID, "resolve_missed_arrivals", 0, 0)
	}

	stays, err := db.Select[models.Stay](ctx, `
		select * from stays
		where property_id = ? and status = 'confirmed'
		  and arrival_date <= ? and late_arrival_expected = false
		order by id asc
	`, prop.ID, bizDate)
	if err != nil {
		return 0, 0, err
	}

	processed, failed := 0, 0
	for _, s := range stays {
		if err := markStayNoShowForAudit(ctx, prop.ID, s.ID, bizDate); err != nil {
			failed++
			_ = createAuditException(ctx, prop.ID, auditID, "resolve_missed_arrivals", s.ID, "missed_arrival", err.Error())
			continue
		}
		processed++
	}
	return processed, failed, upsertAuditStep(ctx, prop.ID, auditID, "resolve_missed_arrivals", processed, failed)
}

func markStayNoShowForAudit(ctx context.Context, propertyID, stayID int64, bizDate date.Date) error {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		stay, err := LockStay(ctx, propertyID, stayID)
		if err != nil {
			return err
		}
		if stay.Status == models.StayNoShow {
			return nil
		}
		if stay.Status != models.StayConfirmed {
			return nil
		}
		stay.Status = models.StayNoShow
		if err := model.Save(ctx, &stay); err != nil {
			return err
		}
		return core.LogActivity(ctx, new(propertyID), nil, "reservation.no_show", "stay", stay.ID, map[string]any{
			"reference": stay.Reference, "business_date": bizDate.String(),
		})
	})
	if err != nil {
		return err
	}
	// A pre-arrival door code must stop working once the stay is a no-show and the unit can be resold.
	return event.Dispatch(ctx, events.StayPasscodeSyncNeeded{PropertyID: propertyID, StayID: stayID})
}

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
	if err := extendOverdueStayOneNightTx(ctx, prop, stay, bizDate); err != nil {
		return err
	}
	// The door code must cover the extra night, or the guest is locked out the next morning.
	return event.Dispatch(ctx, events.StayPasscodeSyncNeeded{PropertyID: prop.ID, StayID: stay.ID})
}

func extendOverdueStayOneNightTx(ctx context.Context, prop *models.Property, stay models.Stay, bizDate date.Date) error {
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

		if _, err := LockUnitType(ctx, prop.ID, locked.UnitTypeID); err != nil {
			return err
		}
		if locked.UnitID == nil {
			return fmt.Errorf("stay has no assigned unit to extend for night %s", bizDate.String())
		}
		free, err := inventory.IsUnitFree(ctx, prop.ID, *locked.UnitID, bizDate, nextDep)
		if err != nil {
			return err
		}
		if !free {
			return fmt.Errorf("unit is not free to extend for night %s", bizDate.String())
		}

		qn, err := overdueNightQuote(ctx, prop, locked, bizDate, nextDep)
		if err != nil {
			return err
		}

		if _, err := db.Exec(ctx, `
			insert into stay_nights (
				stay_id, unit_id, rate_plan_id, date,
				base_amount, extra_amount, supplement_amount, discount_amount, amount
			) values (?, ?, ?, ?, ?, ?, ?, ?, ?)
			on conflict (stay_id, date) do nothing
		`, locked.ID, locked.UnitID, locked.RatePlanID, bizDate,
			qn.BaseAmount, qn.ExtraAmount, qn.SupplementAmount, qn.DiscountAmount, qn.Amount); err != nil {
			return err
		}

		locked.DepartureDate = nextDep
		if err := model.Save(ctx, &locked); err != nil {
			return err
		}
		return core.LogActivity(ctx, new(prop.ID), nil, "reservation.extended_by_audit", "stay", locked.ID, map[string]any{
			"reference": locked.Reference, "new_departure_date": nextDep.String(),
		})
	})
}

func runPostNightlyChargesStep(ctx context.Context, prop *models.Property, auditID int64, bizDate date.Date) (int, int, error) {
	if done, p, f, err := auditStepCompleted(ctx, auditID, "post_nightly_charges"); err != nil || done {
		return p, f, err
	}
	if err := resetStepExceptions(ctx, auditID, "post_nightly_charges"); err != nil {
		return 0, 0, err
	}

	stayIDs, err := db.Select[int64](ctx, `
		select distinct s.id
		from stays s
		join stay_nights sn on sn.stay_id = s.id
		where s.property_id = ? and s.status = 'checked_in' and s.unit_id is not null and sn.date = ?
		order by s.id asc
	`, prop.ID, bizDate)
	if err != nil {
		return 0, 0, err
	}

	processed, failed := 0, 0
	for _, stayID := range stayIDs {
		if _, err := postNightChargeForAudit(ctx, prop, stayID, &bizDate); err != nil {
			failed++
			if exErr := createAuditException(ctx, prop.ID, auditID, "post_nightly_charges", stayID, "room_charge", err.Error()); exErr != nil {
				return processed, failed, exErr
			}
			continue
		}
		processed++
	}
	return processed, failed, upsertAuditStep(ctx, prop.ID, auditID, "post_nightly_charges", processed, failed)
}

func runMarkUnitsDirtyStep(ctx context.Context, propertyID, auditID int64, bizDate date.Date) (int, error) {
	if done, p, _, err := auditStepCompleted(ctx, auditID, "mark_units_dirty"); err != nil || done {
		return p, err
	}
	type dirtyUnitRow struct {
		UnitID int64 `db:"unit_id"`
		StayID int64 `db:"stay_id"`
	}
	rows, err := db.Select[dirtyUnitRow](ctx, `
		select distinct s.unit_id, s.id as stay_id
		from stays s
		join stay_nights sn on sn.stay_id = s.id
		where s.property_id = ? and s.status = 'checked_in' and s.unit_id is not null and sn.date = ?
	`, propertyID, bizDate)
	if err != nil {
		return 0, err
	}
	nextDate := bizDate.AddDays(1)
	updated := 0
	for _, r := range rows {
		if _, err := db.Exec(ctx, "update units set housekeeping_status = 'dirty', updated_at = now() where id = ? and property_id = ?", r.UnitID, propertyID); err != nil {
			return updated, err
		}
		if err := housekeeping.CreateTurnoverTaskFromAudit(ctx, propertyID, r.UnitID, new(r.StayID), nextDate); err != nil {
			return updated, err
		}
		updated++
	}
	return updated, upsertAuditStep(ctx, propertyID, auditID, "mark_units_dirty", updated, 0)
}

func runSnapshotStatisticsStep(ctx context.Context, propertyID, auditID int64, bizDate date.Date) error {
	if done, _, _, err := auditStepCompleted(ctx, auditID, "snapshot_statistics"); err != nil || done {
		return err
	}
	if _, err := SnapshotDailyStatistics(ctx, propertyID, bizDate); err != nil {
		return err
	}
	return upsertAuditStep(ctx, propertyID, auditID, "snapshot_statistics", 1, 0)
}

func createAuditException(ctx context.Context, propertyID, auditID int64, step string, stayID int64, exType, message string) error {
	ex := models.NightAuditException{
		PropertyID: propertyID, NightAuditID: auditID, Step: step,
		StayID: new(stayID), Type: exType, Message: message,
	}
	return model.Create(ctx, &ex)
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
		return inventory.QuotedNight{}, fmt.Errorf("no rate available to extend night %s", bizDate.String())
	}
	return quote.Nights[0], nil
}
