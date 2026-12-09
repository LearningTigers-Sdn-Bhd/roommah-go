package aiassistant

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

func CloseQuietThreads(ctx context.Context) error {
	now := date.Now(ctx)
	return maintainThreads(ctx, func(propertyID int64) error {
		_, err := db.Exec(ctx, `
			update ai_threads set status = ?
			where property_id = ? and status = ? and greatest(last_message_at, resolved_at) <= case
				when place = ? then ?::timestamptz else ?::timestamptz end
		`, models.AIThreadClosed, propertyID, models.AIThreadOpen, models.AIPlaceAPI, now.Add(-24*time.Hour), now.AddDate(0, 0, -7))
		return err
	})
}

func PurgeMessageText(ctx context.Context) error {
	cutoff := date.Now(ctx).AddDate(0, 0, -90)
	return maintainThreads(ctx, func(propertyID int64) error {
		return db.Transaction(ctx, func(ctx context.Context) error {
			if _, err := db.Exec(ctx, `
				update ai_threads set handover_summary = null
				where property_id = ? and handover_summary is not null and escalated_at <= ?
			`, propertyID, cutoff); err != nil {
				return err
			}
			if _, err := db.Exec(ctx, `
				update ai_contacts set name = null, phone_encrypted = null
				where property_id = ? and last_seen_at <= ? and (name is not null or phone_encrypted is not null)
			`, propertyID, cutoff); err != nil {
				return err
			}
			_, err := db.Exec(ctx, "delete from ai_messages where property_id = ? and created_at <= ?", propertyID, cutoff)
			return err
		})
	})
}

func maintainThreads(ctx context.Context, run func(propertyID int64) error) error {
	ids, err := db.Select[int64](ctx, "select id from properties order by id")
	if err != nil {
		return err
	}
	for _, id := range ids {
		if problem := run(id); problem != nil {
			err = errors.Join(err, problem)
		}
	}
	return err
}
