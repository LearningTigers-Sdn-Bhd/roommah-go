package onboarding

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/urls"

	"app/actions/core"
	"app/mails"
	"app/models"
)

func SendOnboardingReminders(ctx context.Context) (int, error) {
	const batchSize = 100
	cutoff := date.Now(ctx).Add(-24 * time.Hour)
	var lastID int64
	var sent int
	var failures error
	for {
		ids, err := db.Select[int64](ctx, `
			select id from properties where id > ? and status in ('onboarding', 'rejected')
				and coalesce(onboarding_last_activity_at, onboarding_started_at, created_at) <= ?
				and onboarding_reminder_stage < 2
			order by id limit ?
		`, lastID, cutoff, batchSize)
		if err != nil {
			return sent, errors.Join(failures, err)
		}
		for _, id := range ids {
			lastID = id
			ok, err := sendOnboardingReminder(ctx, id)
			if err != nil {
				failures = errors.Join(failures, fmt.Errorf("onboarding reminder for property %d: %w", id, err))
			} else if ok {
				sent++
			}
		}
		if len(ids) < batchSize {
			return sent, failures
		}
	}
}

func sendOnboardingReminder(ctx context.Context, propertyID int64) (bool, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (bool, error) {
		prop, err := db.SelectOne[models.Property](ctx, "select * from properties where id = ? for update", propertyID)
		if db.IsNotFound(err) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		stage, kind := dueOnboardingReminder(date.Now(ctx), prop)
		if kind == "" {
			return false, nil
		}
		owners, err := activeVerifiedPropertyOwners(ctx, prop.ID)
		if err != nil || len(owners) == 0 {
			return false, err
		}
		owner := owners[0]
		mailOn, inAppOn, err := core.LoadUserNotificationPreference(ctx, prop.ID, owner.ID, models.NotifOnboardingReminder)
		if err != nil || (!mailOn && !inAppOn) {
			return false, err
		}
		day, err := CurrentPropertyLocalDate(ctx, prop.ID)
		if err != nil {
			return false, err
		}
		claimed, err := claimOnboardingReminder(ctx, prop.ID, kind, day, stage)
		if err != nil || !claimed {
			return false, err
		}
		return true, deliverOnboardingReminder(ctx, &prop, &owner, mailOn, inAppOn)
	})
}

func dueOnboardingReminder(now time.Time, prop models.Property) (int, models.OnboardingReminderKind) {
	if prop.Status != models.PropertyOnboarding && prop.Status != models.PropertyRejected {
		return 0, ""
	}
	idle := now.Sub(OnboardingLastActivity(prop))
	switch {
	case idle >= 72*time.Hour && prop.OnboardingReminderStage < 2:
		return 2, models.OnboardingReminder72Hours
	case idle >= 24*time.Hour && prop.OnboardingReminderStage < 1:
		return 1, models.OnboardingReminder24Hours
	default:
		return 0, ""
	}
}

func OnboardingLastActivity(prop models.Property) time.Time {
	if prop.OnboardingLastActivityAt != nil {
		return *prop.OnboardingLastActivityAt
	}
	if prop.OnboardingStartedAt != nil {
		return *prop.OnboardingStartedAt
	}
	return prop.CreatedAt
}

func claimOnboardingReminder(ctx context.Context, propertyID int64, kind models.OnboardingReminderKind, day date.Date, stage int) (bool, error) {
	result, err := db.Exec(ctx, `
		insert into onboarding_reminder_claims (property_id, kind, local_day, created_at)
		values (?, ?, ?, ?) on conflict (property_id, kind, local_day) do nothing
	`, propertyID, kind, day, date.Now(ctx))
	if err != nil {
		return false, err
	}
	count, err := result.RowsAffected()
	if err != nil || count == 0 {
		return false, err
	}
	_, err = db.Exec(ctx, "update properties set onboarding_reminder_stage = ? where id = ?", stage, propertyID)
	return true, err
}

func deliverOnboardingReminder(ctx context.Context, prop *models.Property, owner *models.User, mailOn, inAppOn bool) error {
	progress, err := OnboardingProgress(ctx, prop)
	if err != nil {
		return err
	}
	key, title := progress.FirstRequiredStep()
	path := "/p/" + prop.Code + "/onboarding/" + string(key)
	const heading = "Continue your property setup"
	message := fmt.Sprintf("Your setup for %s is waiting. Open %s to continue.", prop.Name, title)
	if inAppOn {
		entry := models.StaffNotification{
			PropertyID: prop.ID, UserID: owner.ID, NotificationType: models.NotifOnboardingReminder,
			Title: heading, Body: message, ActionURL: path,
		}
		if err := model.Create(ctx, &entry); err != nil {
			return err
		}
	}
	if !mailOn {
		return nil
	}

	// Keep the property locked through delivery so a concurrent approval cannot make the reminder stale.
	return mail.To(owner.MailAddress()).Send(ctx, mails.OnboardingMail{
		PropertyName: prop.Name, Title: heading, Body: message,
		ActionLabel: "Continue setup", ActionURL: urls.To(ctx, path),
	})
}
