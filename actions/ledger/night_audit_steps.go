package ledger

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/actions/core"
	"app/actions/housekeeping"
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
		if err := markStayNoShowForAudit(ctx, prop, s.ID, bizDate); err != nil {
			failed++
			_ = createAuditException(ctx, prop.ID, auditID, "resolve_missed_arrivals", s.ID, "missed_arrival", err.Error())
			continue
		}
		processed++
	}
	return processed, failed, upsertAuditStep(ctx, prop.ID, auditID, "resolve_missed_arrivals", processed, failed)
}

func markStayNoShowForAudit(ctx context.Context, prop *models.Property, stayID int64, bizDate date.Date) error {
	propertyID := prop.ID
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
		if err := CancelEndedStayFacilityBookingsTx(ctx, prop, nil, stay.ID); err != nil {
			return err
		}
		if err := RecordBookingWebhook(ctx, prop, stay, models.WebhookBookingNoShow); err != nil {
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
		where s.property_id = ? and s.status = 'checked_in'
		  and (s.unit_id is not null or s.bed_id is not null) and sn.date = ?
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
	bedUpdated, err := markStayOverBedsDirtyStep(ctx, propertyID, bizDate, nextDate)
	if err != nil {
		return updated, err
	}
	updated += bedUpdated
	return updated, upsertAuditStep(ctx, propertyID, auditID, "mark_units_dirty", updated, 0)
}

func markStayOverBedsDirtyStep(ctx context.Context, propertyID int64, bizDate, nextDate date.Date) (int, error) {
	type dirtyBedRow struct {
		BedID  int64 `db:"bed_id"`
		StayID int64 `db:"stay_id"`
	}
	rows, err := db.Select[dirtyBedRow](ctx, `
		select distinct coalesce(sn.bed_id, s.bed_id) as bed_id, s.id as stay_id
		from stays s
		join stay_nights sn on sn.stay_id = s.id
		where s.property_id = ? and s.status = 'checked_in'
		  and coalesce(sn.bed_id, s.bed_id) is not null and sn.date = ?
	`, propertyID, bizDate)
	if err != nil {
		return 0, err
	}
	updated := 0
	for _, r := range rows {
		if err := housekeeping.MarkBedDirtyFromAuditTx(ctx, propertyID, r.BedID, new(r.StayID), nextDate); err != nil {
			return updated, err
		}
		updated++
	}
	return updated, nil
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
