package accounting

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/actions/core"
	"app/integrations/bukku"
	"app/models"
	"app/notifications"
)

func startSync(ctx context.Context, p models.Property, day models.BusinessDate) (models.AccountingSync, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.AccountingSync, error) {
		row, err := db.SelectOne[models.AccountingSync](ctx, `
            insert into accounting_syncs (property_id, business_date_id, status, idempotency_key, attempts, updated_at)
            values (?, ?, 'pending', ?, 1, ?)
            on conflict (property_id, business_date_id) do update
            set attempts = accounting_syncs.attempts + 1, updated_at = excluded.updated_at
            where accounting_syncs.status not in ('pushed','skipped')
            returning *
        `, p.ID, day.ID, Reference(&p, day.Date), date.Now(ctx))
		if db.IsNotFound(err) {
			return models.AccountingSync{}, nil
		}
		if err != nil {
			return row, err
		}
		err = core.LogActivity(ctx, &row.PropertyID, nil, "accounting.push_attempted", "accounting_sync", row.ID,
			map[string]any{"reference": row.IdempotencyKey, "attempt": row.Attempts})
		return row, err
	})
}

func markSending(ctx context.Context, row models.AccountingSync, conn models.AccountingConnection, digest string) error {
	_, err := db.SelectOne[int64](ctx, `
        update accounting_syncs set sent_at = ?, company_digest = ? where property_id = ? and id = ? and sent_at is null
        and exists (select 1 from accounting_connections where property_id = ? and enabled and updated_at = ?)
        returning id
    `, date.Now(ctx), digest, row.PropertyID, row.ID, conn.PropertyID, conn.UpdatedAt)
	if db.IsNotFound(err) {
		return ErrConnectionChanged
	}
	return err
}

func completePush(ctx context.Context, row models.AccountingSync, status models.AccountingSyncStatus, externalID string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, `
            update accounting_syncs set status = ?, external_id = nullif(?, ''), last_error = null,
                pushed_at = case when ? = 'pushed' then ?::timestamptz else null end, updated_at = ?
            where property_id = ? and id = ?
        `, status, externalID, status, date.Now(ctx), date.Now(ctx), row.PropertyID, row.ID); err != nil {
			return err
		}
		return core.LogActivity(ctx, &row.PropertyID, nil, "accounting."+string(status), "accounting_sync", row.ID,
			map[string]any{"reference": row.IdempotencyKey, "external_id": externalID})
	})
}

func failPush(ctx context.Context, attempt pushAttempt, cause error, allowResend bool) error {
	row := attempt.sync
	msg := pushFailureMessage(cause)
	notified := row.FailureNotifiedAt
	if notified == nil {
		notified = new(date.Now(ctx))
	}
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, `
            update accounting_syncs set status = 'failed', last_error = ?, updated_at = ?,
                sent_at = case when ? then null else sent_at end,
                company_digest = case when ? then null else company_digest end,
                failure_notified_at = coalesce(failure_notified_at, ?)
            where property_id = ? and id = ?
        `, msg, date.Now(ctx), allowResend, allowResend, notified, row.PropertyID, row.ID); err != nil {
			return err
		}
		return core.LogActivity(ctx, &row.PropertyID, nil, "accounting.push_failed", "accounting_sync", row.ID,
			map[string]any{"reference": row.IdempotencyKey, "attempt": row.Attempts})
	})
	if err == nil && row.FailureNotifiedAt == nil {
		err = notifyFirstFailure(ctx, attempt, msg)
	}
	return errors.Join(errors.New(msg), err)
}

func pushFailureMessage(err error) string {
	var providerError *bukku.APIError
	switch {
	case errors.Is(err, ErrPendingConfirmation):
		return ErrPendingConfirmation.Error()
	case errors.Is(err, ErrConnection), errors.Is(err, ErrConnectionChanged), errors.Is(err, ErrMapping):
		return err.Error()
	case errors.As(err, &providerError):
		return providerError.Error()
	default:
		return "Roommah could not prepare the daily journal. Retry or contact support."
	}
}

func notifyFirstFailure(ctx context.Context, a pushAttempt, message string) error {
	p := a.property
	recipients, err := core.ActiveStaffWithPermission(ctx, p.ID, models.PermAccountingManage, nil)
	if err != nil || len(recipients) == 0 {
		return err
	}
	payload := notifications.StaffEventPayload{PropertyName: p.Name,
		Title: fmt.Sprintf("Bukku journal needs attention for %s", a.day.Date), Body: message,
		ActionLabel: "View accounting history", ActionURL: "/p/" + p.Code + "/settings/accounting/history"}
	return core.DispatchStaffNotification(ctx, p.ID, nil, nil, models.NotifAccountingSyncFailed, recipients,
		payload, notifications.AccountingSyncFailed{SyncID: a.sync.ID, StaffEventPayload: payload})
}
