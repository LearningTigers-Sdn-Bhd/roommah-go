package core

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type StaffNotificationItem struct {
	ID               int64   `json:"id"`
	NotificationType string  `json:"notificationType"`
	Title            string  `json:"title"`
	Body             string  `json:"body"`
	ActionURL        string  `json:"actionUrl"`
	ReadAt           *string `json:"readAt"`
	CreatedAt        string  `json:"createdAt"`
}

type NotificationPreferenceRow struct {
	Type           models.NotificationType `json:"type"`
	Label          string                  `json:"label"`
	Description    string                  `json:"description"`
	Group          string                  `json:"group"`
	SupportsMail   bool                    `json:"supportsMail"`
	SupportsInApp  bool                    `json:"supportsInApp"`
	CanOptOutMail  bool                    `json:"canOptOutMail"`
	CanOptOutInApp bool                    `json:"canOptOutInApp"`
	MailEnabled    bool                    `json:"mailEnabled"`
	InAppEnabled   bool                    `json:"inAppEnabled"`
}

type PreferenceInput struct {
	Type         models.NotificationType `json:"type"`
	MailEnabled  bool                    `json:"mail_enabled"`
	InAppEnabled bool                    `json:"in_app_enabled"`
}

func ListStaffNotifications(ctx context.Context, prop *models.Property, user *models.User) ([]StaffNotificationItem, int, error) {
	rows, err := model.Query[models.StaffNotification]().
		WhereEq("property_id", prop.ID).
		WhereEq("user_id", user.ID).
		OrderByDesc("id").
		Limit(50).
		Get(ctx)
	if err != nil {
		return nil, 0, err
	}
	unread := 0
	out := make([]StaffNotificationItem, len(rows))
	for i, r := range rows {
		var readAt *string
		if r.ReadAt != nil {
			s := r.ReadAt.Format("2006-01-02 15:04")
			readAt = &s
		} else {
			unread++
		}
		out[i] = StaffNotificationItem{
			ID:               r.ID,
			NotificationType: string(r.NotificationType),
			Title:            r.Title,
			Body:             r.Body,
			ActionURL:        r.ActionURL,
			ReadAt:           readAt,
			CreatedAt:        r.CreatedAt.Format("2006-01-02 15:04"),
		}
	}
	return out, unread, nil
}

func MarkNotificationRead(ctx context.Context, prop *models.Property, user *models.User, notifID int64) error {
	row, err := model.Query[models.StaffNotification]().
		WhereEq("id", notifID).WhereEq("property_id", prop.ID).WhereEq("user_id", user.ID).First(ctx)
	if err != nil {
		return err
	}
	if row.ReadAt == nil {
		now := date.Now(ctx)
		row.ReadAt = &now
		return model.Save(ctx, &row)
	}
	return nil
}

func MarkAllNotificationsRead(ctx context.Context, prop *models.Property, user *models.User) error {
	_, err := db.Exec(ctx, `
		update staff_notifications set read_at = ?
		where property_id = ? and user_id = ? and read_at is null
	`, date.Now(ctx), prop.ID, user.ID)
	return err
}

func ListNotificationPreferences(ctx context.Context, prop *models.Property, user *models.User) ([]NotificationPreferenceRow, error) {
	saved, err := model.Query[models.NotificationPreference]().
		WhereEq("property_id", prop.ID).WhereEq("user_id", user.ID).Get(ctx)
	if err != nil {
		return nil, err
	}
	byType := make(map[models.NotificationType]models.NotificationPreference, len(saved))
	for _, p := range saved {
		byType[p.NotificationType] = p
	}
	out := make([]NotificationPreferenceRow, 0, len(models.AllNotificationTypes()))
	for _, t := range models.AllNotificationTypes() {
		meta := t.Meta()
		row := NotificationPreferenceRow{
			Type: t, Label: meta.Label, Description: meta.Description, Group: meta.Group,
			SupportsMail: meta.SupportsMail, SupportsInApp: meta.SupportsInApp,
			CanOptOutMail: meta.CanOptOutMail, CanOptOutInApp: meta.CanOptOutInApp,
			MailEnabled: meta.SupportsMail, InAppEnabled: meta.SupportsInApp,
		}
		if p, ok := byType[t]; ok {
			if meta.SupportsMail && meta.CanOptOutMail {
				row.MailEnabled = p.MailEnabled
			}
			if meta.SupportsInApp && meta.CanOptOutInApp {
				row.InAppEnabled = p.InAppEnabled
			}
		}
		out = append(out, row)
	}
	return out, nil
}

func SaveNotificationPreferences(ctx context.Context, prop *models.Property, user *models.User, items []PreferenceInput) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		for _, item := range items {
			if !models.IsValidNotificationType(item.Type) {
				continue
			}
			meta := item.Type.Meta()
			mailOn := meta.SupportsMail && (!meta.CanOptOutMail || item.MailEnabled)
			inAppOn := meta.SupportsInApp && (!meta.CanOptOutInApp || item.InAppEnabled)
			_, err := db.Exec(ctx, `
				insert into notification_preferences (
					property_id, user_id, notification_type, mail_enabled, in_app_enabled, created_at, updated_at
				) values (?, ?, ?, ?, ?, now(), now())
				on conflict (property_id, user_id, notification_type) do update
				set mail_enabled = excluded.mail_enabled,
				    in_app_enabled = excluded.in_app_enabled,
				    updated_at = now()
			`, prop.ID, user.ID, string(item.Type), mailOn, inAppOn)
			if err != nil {
				return err
			}
		}
		return nil
	})
}
