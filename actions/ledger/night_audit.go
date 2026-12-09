package ledger

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/actions/core"
	"app/events"
	"app/models"
)

var (
	ErrBusinessDateClosed   = errors.New("closed business dates are immutable and reject postings")
	ErrBusinessDateAuditing = errors.New("a night audit is in progress for this business date; try again once it finishes")
	ErrForceReasonRequired  = errors.New("a reason is required for a forced night audit")
	ErrAuditAlreadyRunning  = errors.New("a night audit is already running for this business date")
	ErrBusinessDateNotOver  = errors.New("this business date has not ended yet in the property's time zone")
	ErrBlockedByReadiness   = errors.New("open readiness blockers must be resolved before running the night audit")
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
	switch models.BusinessDateStatus(status) {
	case models.BusinessDateClosed:
		return ErrBusinessDateClosed
	case models.BusinessDateAuditing:
		return ErrBusinessDateAuditing
	default:
		return nil
	}
}

func EnsureBusinessDateNotClosed(ctx context.Context, propertyID int64, targetDate date.Date) error {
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
		PropertyID: prop.ID, Date: prop.BusinessDate,
		Status: models.BusinessDateOpen, OpenedAt: date.Now(ctx),
	}
	return created, model.Create(ctx, &created)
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

	auditProp := *prop
	auditProp.BusinessDate = bd.Date

	_, missedErrs, err := runResolveMissedArrivalsStep(ctx, &auditProp, audit.ID, bd.Date)
	if err != nil {
		return NightAuditResult{}, failNightAudit(ctx, &auditProp, actor, audit.ID, bd.Date, err)
	}
	_, overdueErrs, err := runResolveOverdueDeparturesStep(ctx, &auditProp, audit.ID, bd.Date)
	if err != nil {
		return NightAuditResult{}, failNightAudit(ctx, &auditProp, actor, audit.ID, bd.Date, err)
	}
	posted, postErrs, err := runPostNightlyChargesStep(ctx, &auditProp, audit.ID, bd.Date)
	if err != nil {
		return NightAuditResult{}, failNightAudit(ctx, &auditProp, actor, audit.ID, bd.Date, err)
	}
	addOnErrs, err := runPostScheduledAddOnsStep(ctx, &auditProp, audit.ID, bd.Date)
	if err != nil {
		return NightAuditResult{}, failNightAudit(ctx, &auditProp, actor, audit.ID, bd.Date, err)
	}
	facilityErrs, err := runPostFacilityChargesStep(ctx, &auditProp, audit.ID, bd.Date)
	if err != nil {
		return NightAuditResult{}, failNightAudit(ctx, &auditProp, actor, audit.ID, bd.Date, err)
	}
	dirtyUnits, err := runMarkUnitsDirtyStep(ctx, auditProp.ID, audit.ID, bd.Date)
	if err != nil {
		return NightAuditResult{}, failNightAudit(ctx, &auditProp, actor, audit.ID, bd.Date, err)
	}
	if err := runSnapshotStatisticsStep(ctx, auditProp.ID, audit.ID, bd.Date); err != nil {
		return NightAuditResult{}, failNightAudit(ctx, &auditProp, actor, audit.ID, bd.Date, err)
	}

	totalExceptions := missedErrs + overdueErrs + postErrs + addOnErrs + facilityErrs
	nextDate, finishedAudit, err := runCloseAndOpenNextStep(ctx, &auditProp, actor, bd, audit, posted, totalExceptions, dirtyUnits)
	if err != nil {
		return NightAuditResult{}, failNightAudit(ctx, &auditProp, actor, audit.ID, bd.Date, err)
	}
	if totalExceptions > 0 {
		_ = core.NotifyNightAuditExceptions(ctx, &auditProp, actor, finishedAudit, bd.Date, posted, totalExceptions)
	} else {
		_ = core.NotifyNightAuditCompleted(ctx, &auditProp, actor, finishedAudit, bd.Date, posted, totalExceptions)
	}
	return NightAuditResult{
		Audit: finishedAudit, ClosedDate: bd.Date, NextDate: nextDate,
		PostedCount: posted, ExceptionCount: totalExceptions, DirtyUnits: dirtyUnits,
	}, nil
}

// failNightAudit marks the audit Failed and leaves the date Auditing so the next run resumes cleanly.
func failNightAudit(ctx context.Context, prop *models.Property, actor *models.User, auditID int64, bizDate date.Date, cause error) error {
	if _, err := db.Exec(ctx, "update night_audits set status = ?, updated_at = now() where id = ? and status = ?",
		models.AuditStatusFailed, auditID, models.AuditStatusRunning); err != nil {
		return errors.Join(cause, err)
	}
	_ = core.NotifyNightAuditFailed(ctx, prop, actor, auditID, bizDate)
	return cause
}

type claimedAudit struct {
	bd    models.BusinessDate
	audit models.NightAudit
}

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
		if !forced {
			readiness, err := BuildAuditReadiness(ctx, &lockedProp)
			if err != nil {
				return claimedAudit{}, err
			}
			if readiness.BlockerCount > 0 {
				return claimedAudit{}, ErrBlockedByReadiness
			}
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
	return claimedAudit{bd: bd, audit: audit}, upsertAuditStep(ctx, bd.PropertyID, audit.ID, "claim_business_date", 1, 0)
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

		nextBD := models.BusinessDate{PropertyID: prop.ID, Date: nextDate, Status: models.BusinessDateOpen, OpenedAt: now}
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
		if err := upsertAuditStep(ctx, prop.ID, audit.ID, "close_and_open_next", 1, 0); err != nil {
			return models.NightAudit{}, err
		}

		err := core.LogActivity(ctx, new(prop.ID), actor, "night_audit.completed", "night_audit", audit.ID, map[string]any{
			"closed_date": bd.Date.String(), "next_date": nextDate.String(),
			"posted": posted, "exceptions": exceptions, "dirty_units": dirty, "forced": audit.Forced,
		})
		if err != nil {
			return audit, err
		}
		if err := core.RecordWebhook(ctx, prop.ID, models.WebhookNightAuditCompleted, map[string]any{"night_audit": map[string]any{
			"id": audit.ID, "business_date": bd.Date, "status": audit.Status, "trigger": audit.Trigger, "forced": audit.Forced,
		}}); err != nil {
			return audit, err
		}
		return audit, db.AfterCommit(ctx, func(ctx context.Context) error {
			// After commit: an e-invoice or accounting listener must never undo the close.
			return event.Dispatch(ctx, events.BusinessDateClosed{PropertyID: prop.ID, BusinessDateID: bd.ID})
		})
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
			if errors.Is(err, ErrAuditAlreadyRunning) || errors.Is(err, ErrBusinessDateNotOver) || errors.Is(err, ErrBlockedByReadiness) {
				continue
			}
			errs = append(errs, fmt.Errorf("property %s: %w", props[i].Code, err))
			continue
		}
		ran++
	}
	return ran, errors.Join(errs...)
}
