package actions

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var (
	ErrBusinessDateClosed  = errors.New("closed business dates are immutable and reject postings")
	ErrForceReasonRequired = errors.New("a reason is required for a forced night audit")
	ErrAuditAlreadyRunning = errors.New("a night audit is already running for this business date")
	ErrBusinessDateNotOver = errors.New("this business date has not ended yet in the property's time zone")
)

type NightAuditResult struct {
	Audit          models.NightAudit
	ClosedDate     date.Date
	NextDate       date.Date
	PostedCount    int
	ExceptionCount int
	DirtyUnits     int
}

func EnsureBusinessDateOpen(ctx context.Context, propertyID int64, targetDate date.Date) error {
	status, err := db.SelectOne[string](
		ctx, "select status from business_dates where property_id = ? and date = ?", propertyID, targetDate,
	)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if models.BusinessDateStatus(status) == models.BusinessDateClosed {
		return ErrBusinessDateClosed
	}
	return nil
}

func ensureCurrentBusinessDateTx(ctx context.Context, prop *models.Property) (models.BusinessDate, error) {
	bd, err := db.SelectOne[models.BusinessDate](
		ctx,
		"select * from business_dates where property_id = ? and status in ('open', 'auditing') for update",
		prop.ID,
	)
	if err == nil {
		return bd, nil
	}
	if !db.IsNotFound(err) {
		return models.BusinessDate{}, err
	}

	created := models.BusinessDate{
		PropertyID: prop.ID,
		Date:       prop.BusinessDate,
		Status:     models.BusinessDateOpen,
		OpenedAt:   date.Now(ctx),
	}
	if err := model.Create(ctx, &created); err != nil {
		return models.BusinessDate{}, err
	}
	return created, nil
}

func RunNightAudit(
	ctx context.Context,
	prop *models.Property,
	actor *models.User,
	trigger models.AuditTrigger,
	forced bool,
	forceReason string,
) (NightAuditResult, error) {
	cleanReason := strings.TrimSpace(forceReason)
	if forced && cleanReason == "" {
		return NightAuditResult{}, ErrForceReasonRequired
	}

	bd, audit, err := claimBusinessDateForAudit(ctx, prop.ID, actor, trigger, forced, cleanReason)
	if err != nil {
		return NightAuditResult{}, err
	}

	// Reload property using the claimed business date so postings target bd.Date.
	auditProp := *prop
	auditProp.BusinessDate = bd.Date

	posted, exceptions, err := runPostNightlyChargesStep(ctx, &auditProp, audit.ID, bd.Date)
	if err != nil {
		return NightAuditResult{}, failNightAudit(ctx, audit.ID, err)
	}

	dirtyUnits, err := runMarkUnitsDirtyStep(ctx, auditProp.ID, audit.ID, bd.Date)
	if err != nil {
		return NightAuditResult{}, failNightAudit(ctx, audit.ID, err)
	}

	nextDate, finishedAudit, err := runCloseAndOpenNextStep(ctx, &auditProp, actor, bd, audit, posted, exceptions, dirtyUnits)
	if err != nil {
		return NightAuditResult{}, failNightAudit(ctx, audit.ID, err)
	}

	return NightAuditResult{
		Audit: finishedAudit, ClosedDate: bd.Date, NextDate: nextDate,
		PostedCount: posted, ExceptionCount: exceptions, DirtyUnits: dirtyUnits,
	}, nil
}

// failNightAudit marks the audit Failed and leaves the date Auditing, so the next run resumes it
// instead of being refused as already running. Every step is replay-safe.
func failNightAudit(ctx context.Context, auditID int64, cause error) error {
	if _, err := db.Exec(ctx, "update night_audits set status = ?, updated_at = now() where id = ? and status = ?",
		models.AuditStatusFailed, auditID, models.AuditStatusRunning); err != nil {
		return errors.Join(cause, err)
	}
	return cause
}

type claimedAudit struct {
	bd    models.BusinessDate
	audit models.NightAudit
}

// claimBusinessDateForAudit moves the open date to Auditing and starts its audit, or takes back a Failed audit.
// A new audit only starts once the business date has ended in the property's time zone; forcing never skips that.
func claimBusinessDateForAudit(
	ctx context.Context,
	propertyID int64,
	actor *models.User,
	trigger models.AuditTrigger,
	forced bool,
	cleanReason string,
) (models.BusinessDate, models.NightAudit, error) {
	res, err := db.TransactionValue(ctx, func(ctx context.Context) (claimedAudit, error) {
		lockedProp, err := db.SelectOne[models.Property](ctx, "select * from properties where id = ? for update", propertyID)
		if err != nil {
			return claimedAudit{}, err
		}
		bd, err := ensureCurrentBusinessDateTx(ctx, &lockedProp)
		if err != nil {
			return claimedAudit{}, err
		}
		if bd.Status == models.BusinessDateAuditing {
			return resumeFailedAuditTx(ctx, bd, actor, forced, cleanReason)
		}
		if err := ensureBusinessDateEnded(ctx, propertyID, bd.Date); err != nil {
			return claimedAudit{}, err
		}
		return startAuditTx(ctx, bd, actor, trigger, forced, cleanReason)
	})
	return res.bd, res.audit, err
}

func ensureBusinessDateEnded(ctx context.Context, propertyID int64, bizDate date.Date) error {
	tz, err := db.SelectOne[string](ctx, "select time_zone from property_settings where property_id = ?", propertyID)
	if db.IsNotFound(err) || (err == nil && tz == "") {
		tz = "Asia/Kuala_Lumpur"
	} else if err != nil {
		return err
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return err
	}
	if !bizDate.Before(date.TodayIn(ctx, loc)) {
		return ErrBusinessDateNotOver
	}
	return nil
}

func resumeFailedAuditTx(ctx context.Context, bd models.BusinessDate, actor *models.User, forced bool, cleanReason string) (claimedAudit, error) {
	audit, err := db.SelectOne[models.NightAudit](ctx,
		"select * from night_audits where business_date_id = ? and status = ? order by id desc limit 1 for update",
		bd.ID, models.AuditStatusFailed)
	if db.IsNotFound(err) {
		return claimedAudit{}, ErrAuditAlreadyRunning
	}
	if err != nil {
		return claimedAudit{}, err
	}
	audit.Status = models.AuditStatusRunning
	if actor != nil {
		audit.RunBy = new(actor.ID)
	}
	if forced {
		audit.Forced = true
		audit.ForceReason = &cleanReason
	}
	return claimedAudit{bd: bd, audit: audit}, model.Save(ctx, &audit)
}

func startAuditTx(
	ctx context.Context,
	bd models.BusinessDate,
	actor *models.User,
	trigger models.AuditTrigger,
	forced bool,
	cleanReason string,
) (claimedAudit, error) {
	bd.Status = models.BusinessDateAuditing
	if err := model.Save(ctx, &bd); err != nil {
		return claimedAudit{}, err
	}

	var runBy *int64
	if actor != nil {
		runBy = new(actor.ID)
	}
	var reasonPtr *string
	if forced {
		reasonPtr = &cleanReason
	}
	now := date.Now(ctx)
	audit := models.NightAudit{
		PropertyID: bd.PropertyID, BusinessDateID: bd.ID, Trigger: trigger,
		Status: models.AuditStatusRunning, StartedAt: now, RunBy: runBy,
		Forced: forced, ForceReason: reasonPtr,
	}
	if err := model.Create(ctx, &audit); err != nil {
		return claimedAudit{}, err
	}

	step := models.NightAuditStep{
		PropertyID: bd.PropertyID, NightAuditID: audit.ID, Step: "claim_business_date",
		Status: models.AuditStepCompleted, ProcessedCount: 1, StartedAt: now, FinishedAt: &now,
	}
	return claimedAudit{bd: bd, audit: audit}, model.Create(ctx, &step)
}

func runPostNightlyChargesStep(ctx context.Context, prop *models.Property, auditID int64, bizDate date.Date) (int, int, error) {
	started := date.Now(ctx)
	stayIDs, err := db.Select[int64](ctx, `
		select distinct s.id
		from stays s
		join stay_nights sn on sn.stay_id = s.id
		where s.property_id = ?
		  and s.status = 'checked_in'
		  and sn.date = ?
		order by s.id asc
	`, prop.ID, bizDate)
	if err != nil {
		return 0, 0, err
	}

	processed, failed := 0, 0
	for _, stayID := range stayIDs {
		_, err := PostNightCharge(ctx, prop, nil, stayID, &bizDate)
		if err != nil {
			failed++
			ex := models.NightAuditException{
				PropertyID: prop.ID, NightAuditID: auditID, Step: "post_nightly_charges",
				StayID: new(stayID), Type: "room_charge", Message: err.Error(),
			}
			if createErr := model.Create(ctx, &ex); createErr != nil {
				return processed, failed, createErr
			}
			continue
		}
		processed++
	}

	finished := date.Now(ctx)
	step := models.NightAuditStep{
		PropertyID: prop.ID, NightAuditID: auditID, Step: "post_nightly_charges",
		Status: models.AuditStepCompleted, ProcessedCount: processed, FailedCount: failed,
		StartedAt: started, FinishedAt: &finished,
	}
	return processed, failed, model.Create(ctx, &step)
}

func runMarkUnitsDirtyStep(ctx context.Context, propertyID, auditID int64, bizDate date.Date) (int, error) {
	started := date.Now(ctx)
	unitIDs, err := db.Select[int64](ctx, `
		select distinct s.unit_id
		from stays s
		join stay_nights sn on sn.stay_id = s.id
		where s.property_id = ?
		  and s.status = 'checked_in'
		  and s.unit_id is not null
		  and sn.date = ?
	`, propertyID, bizDate)
	if err != nil {
		return 0, err
	}

	updated := 0
	for _, uid := range unitIDs {
		if _, err := db.Exec(ctx, "update units set housekeeping_status = 'dirty', updated_at = now() where id = ? and property_id = ?", uid, propertyID); err != nil {
			return updated, err
		}
		updated++
	}

	finished := date.Now(ctx)
	step := models.NightAuditStep{
		PropertyID: propertyID, NightAuditID: auditID, Step: "mark_units_dirty",
		Status: models.AuditStepCompleted, ProcessedCount: updated,
		StartedAt: started, FinishedAt: &finished,
	}
	return updated, model.Create(ctx, &step)
}

func runCloseAndOpenNextStep(
	ctx context.Context,
	prop *models.Property,
	actor *models.User,
	bd models.BusinessDate,
	audit models.NightAudit,
	posted, exceptions, dirty int,
) (date.Date, models.NightAudit, error) {
	nextDate := bd.Date.AddDays(1)
	finishedAudit, err := db.TransactionValue(ctx, func(ctx context.Context) (models.NightAudit, error) {
		now := date.Now(ctx)
		var actorID *int64
		if actor != nil {
			actorID = new(actor.ID)
		}

		bd.Status = models.BusinessDateClosed
		bd.ClosedAt = &now
		bd.ClosedBy = actorID
		if err := model.Save(ctx, &bd); err != nil {
			return models.NightAudit{}, err
		}

		nextBD := models.BusinessDate{
			PropertyID: prop.ID, Date: nextDate, Status: models.BusinessDateOpen, OpenedAt: now,
		}
		if err := model.Create(ctx, &nextBD); err != nil {
			return models.NightAudit{}, err
		}

		if _, err := db.Exec(ctx, "update properties set business_date = ?, updated_at = now() where id = ?", nextDate, prop.ID); err != nil {
			return models.NightAudit{}, err
		}

		audit.Status = models.AuditStatusCompleted
		audit.CompletedAt = &now
		if err := model.Save(ctx, &audit); err != nil {
			return models.NightAudit{}, err
		}

		step := models.NightAuditStep{
			PropertyID: prop.ID, NightAuditID: audit.ID, Step: "close_and_open_next",
			Status: models.AuditStepCompleted, ProcessedCount: 1, StartedAt: now, FinishedAt: &now,
		}
		if err := model.Create(ctx, &step); err != nil {
			return models.NightAudit{}, err
		}

		err := LogActivity(ctx, new(prop.ID), actor, "night_audit.completed", "night_audit", audit.ID, map[string]any{
			"closed_date": bd.Date.String(), "next_date": nextDate.String(),
			"posted": posted, "exceptions": exceptions, "dirty_units": dirty, "forced": audit.Forced,
		})
		return audit, err
	})
	return nextDate, finishedAudit, err
}

func RunScheduledNightAudits(ctx context.Context) (int, error) {
	props, err := model.Query[models.Property]().WhereEq("status", models.PropertyLive).OrderBy("id").Get(ctx)
	if err != nil {
		return 0, err
	}
	ran := 0
	var errs []error
	for i := range props {
		if _, err := RunNightAudit(ctx, &props[i], nil, models.AuditTriggerScheduled, false, ""); err != nil {
			if errors.Is(err, ErrAuditAlreadyRunning) || errors.Is(err, ErrBusinessDateNotOver) {
				continue
			}
			// One property failing must not stop the others; its audit is left Failed to resume.
			errs = append(errs, fmt.Errorf("property %s: %w", props[i].Code, err))
			continue
		}
		ran++
	}
	return ran, errors.Join(errs...)
}
