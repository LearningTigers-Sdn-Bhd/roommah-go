package core

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

const (
	MailLogRetentionDays          = 90
	ReadNotificationRetentionDays = 90
	NotificationRetentionDays     = 365
)

func PruneMailLogs(ctx context.Context) (int64, error) {
	cutoff := date.Now(ctx).AddDate(0, 0, -MailLogRetentionDays)
	res, err := db.Exec(ctx, "delete from mail_logs where queued_at < ?", cutoff)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return n, nil
}

func PruneStaffNotifications(ctx context.Context) (int64, error) {
	now := date.Now(ctx)
	readCutoff := now.AddDate(0, 0, -ReadNotificationRetentionDays)
	allCutoff := now.AddDate(0, 0, -NotificationRetentionDays)
	res, err := db.Exec(ctx, `
		delete from staff_notifications
		where read_at < ? or created_at < ?
	`, readCutoff, allCutoff)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return n, nil
}
