package core

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/notification"

	"app/models"
	"app/notifications"
)

func NotifyBookingCreated(ctx context.Context, prop *models.Property, actor *models.User, stay models.Stay) error {
	recipients, err := ActiveStaffWithPermission(ctx, prop.ID, models.PermReservationsManage, actor)
	if err != nil || len(recipients) == 0 {
		return err
	}
	actionURL := fmt.Sprintf("/p/%s/stays/%d", prop.Code, stay.ID)
	payload := notifications.StaffEventPayload{
		PropertyName: prop.Name,
		Title:        fmt.Sprintf("New booking %s", stay.Reference),
		Body:         fmt.Sprintf("Booking %s was created for %s to %s.", stay.Reference, stay.ArrivalDate, stay.DepartureDate),
		ActionLabel:  "View booking",
		ActionURL:    actionURL,
	}
	return DispatchStaffNotification(ctx, prop.ID, actor, new(stay.ID), models.NotifBookingCreated, recipients, payload, notifications.BookingCreated{
		StayID: stay.ID, StaffEventPayload: payload,
	})
}

func NotifyCleaningAssigned(ctx context.Context, prop *models.Property, actor *models.User, task models.CleaningTask) error {
	if task.AssignedTo == nil || (actor != nil && *task.AssignedTo == actor.ID) {
		return nil
	}
	assignee, err := model.Find[models.User](ctx, *task.AssignedTo)
	if err != nil {
		return err
	}
	unit, err := model.Find[models.Unit](ctx, task.UnitID)
	if err != nil {
		return err
	}
	actionURL := "/p/" + prop.Code + "/cleaning?mine=1"
	payload := notifications.StaffEventPayload{
		PropertyName: prop.Name,
		Title:        fmt.Sprintf("Turnover assigned: %s", unit.Name),
		Body:         fmt.Sprintf("Unit %s is assigned to you for %s.", unit.Name, task.ScheduledDate),
		ActionLabel:  "Open my tasks",
		ActionURL:    actionURL,
	}
	return DispatchStaffNotification(ctx, prop.ID, actor, task.StayID, models.NotifCleaningAssigned, []models.User{assignee}, payload, notifications.CleaningAssigned{
		TaskID: task.ID, StaffEventPayload: payload,
	})
}

func NotifyUnitNeedsMaintenance(ctx context.Context, prop *models.Property, actor *models.User, task models.CleaningTask) error {
	recipients, err := ActiveStaffWithPermission(ctx, prop.ID, models.PermUnitsBlock, actor)
	if err != nil || len(recipients) == 0 {
		return err
	}
	unit, err := model.Find[models.Unit](ctx, task.UnitID)
	if err != nil {
		return err
	}
	actionURL := "/p/" + prop.Code + "/cleaning"
	payload := notifications.StaffEventPayload{
		PropertyName: prop.Name,
		Title:        fmt.Sprintf("Maintenance flagged on %s", unit.Name),
		Body:         fmt.Sprintf("Unit %s was flagged as needing maintenance.", unit.Name),
		ActionLabel:  "View cleaning board",
		ActionURL:    actionURL,
	}
	return DispatchStaffNotification(ctx, prop.ID, actor, task.StayID, models.NotifUnitNeedsMaintenance, recipients, payload, notifications.UnitNeedsMaintenance{
		TaskID: task.ID, StaffEventPayload: payload,
	})
}

func NotifyPreCheckInCompleted(ctx context.Context, prop *models.Property, stay models.Stay) error {
	recipients, err := ActiveStaffWithPermission(ctx, prop.ID, models.PermReservationsView, nil)
	if err != nil || len(recipients) == 0 {
		return err
	}
	actionURL := fmt.Sprintf("/p/%s/stays/%d/registration-card", prop.Code, stay.ID)
	payload := notifications.StaffEventPayload{
		PropertyName: prop.Name,
		Title:        fmt.Sprintf("Pre-check-in completed: %s", stay.Reference),
		Body:         fmt.Sprintf("Online pre-check-in and registration card signed for booking %s.", stay.Reference),
		ActionLabel:  "View registration card",
		ActionURL:    actionURL,
	}
	return DispatchStaffNotification(ctx, prop.ID, nil, new(stay.ID), models.NotifPreCheckInCompleted, recipients, payload, notifications.PreCheckInCompleted{
		StayID: stay.ID, StaffEventPayload: payload,
	})
}

func NotifyNightAuditCompleted(ctx context.Context, prop *models.Property, actor *models.User, audit models.NightAudit, closedDate date.Date, posted, exceptions int) error {
	recipients, err := ActiveStaffWithPermission(ctx, prop.ID, models.PermNightAuditRun, nil)
	if err != nil || len(recipients) == 0 {
		return err
	}
	actionURL := "/p/" + prop.Code + "/night-audit"
	payload := notifications.StaffEventPayload{
		PropertyName: prop.Name,
		Title:        fmt.Sprintf("Night audit completed for %s", closedDate),
		Body:         fmt.Sprintf("Posted %d nightly charge(s) with %d exception(s).", posted, exceptions),
		ActionLabel:  "View night audit",
		ActionURL:    actionURL,
	}
	return DispatchStaffNotification(ctx, prop.ID, actor, nil, models.NotifNightAuditCompleted, recipients, payload, notifications.NightAuditCompleted{
		AuditID: audit.ID, StaffEventPayload: payload,
	})
}

func DispatchStaffNotification[N notification.Notification[*models.User]](
	ctx context.Context,
	propertyID int64,
	actor *models.User,
	stayID *int64,
	notifType models.NotificationType,
	recipients []models.User,
	payload notifications.StaffEventPayload,
	notif N,
) error {
	for i := range recipients {
		u := recipients[i]
		mailOn, inAppOn, err := LoadUserNotificationPreference(ctx, propertyID, u.ID, notifType)
		if err != nil {
			return err
		}
		if inAppOn {
			entry := models.StaffNotification{
				PropertyID:       propertyID,
				UserID:           u.ID,
				NotificationType: notifType,
				Title:            payload.Title,
				Body:             payload.Body,
				ActionURL:        payload.ActionURL,
			}
			if err := model.Create(ctx, &entry); err != nil {
				return err
			}
		}
		if mailOn && u.Email != "" {
			ref, err := RecordMailLog(ctx, propertyID, stayID, models.RecipientStaff, new(u.ID), string(notifType), nil, actor)
			if err != nil {
				return err
			}
			if tracked, ok := any(&notif).(interface{ SetDeliveryRef(string) }); ok {
				tracked.SetDeliveryRef(ref)
			}
			if err := notification.Queue(ctx, notif, &u); err != nil {
				return err
			}
		}
	}
	return nil
}

func ActiveStaffWithPermission(ctx context.Context, propertyID int64, perm models.Permission, exclude *models.User) ([]models.User, error) {
	var excludeID int64
	if exclude != nil {
		excludeID = exclude.ID
	}
	return db.Select[models.User](ctx, `
		select distinct u.*
		from property_memberships pm
		join users u on u.id = pm.user_id
		join roles r on r.id = pm.role_id
		left join role_permissions rp on rp.role_id = r.id and rp.permission = ?
		where pm.property_id = ?
		  and pm.deactivated_at is null
		  and u.deactivated_at is null
		  and not u.is_company_user
		  and u.id <> ?
		  and (r.default_role = 'owner' or rp.permission is not null)
		order by u.id asc
	`, string(perm), propertyID, excludeID)
}

func DispatchInAppNotification(
	ctx context.Context,
	propertyID int64,
	notifType models.NotificationType,
	recipients []models.User,
	title, body, actionURL string,
) error {
	for i := range recipients {
		_, inAppOn, err := LoadUserNotificationPreference(ctx, propertyID, recipients[i].ID, notifType)
		if err != nil {
			return err
		}
		if !inAppOn {
			continue
		}
		entry := models.StaffNotification{
			PropertyID:       propertyID,
			UserID:           recipients[i].ID,
			NotificationType: notifType,
			Title:            title,
			Body:             body,
			ActionURL:        actionURL,
		}
		if err := model.Create(ctx, &entry); err != nil {
			return err
		}
	}
	return nil
}

func LoadUserNotificationPreference(ctx context.Context, propertyID, userID int64, notifType models.NotificationType) (bool, bool, error) {
	meta := notifType.Meta()
	mailOn, inAppOn := meta.SupportsMail, meta.SupportsInApp
	if (!meta.SupportsMail || !meta.CanOptOutMail) && (!meta.SupportsInApp || !meta.CanOptOutInApp) {
		return mailOn, inAppOn, nil
	}
	pref, err := model.Query[models.NotificationPreference]().
		WhereEq("property_id", propertyID).
		WhereEq("user_id", userID).
		WhereEq("notification_type", notifType).
		First(ctx)
	if db.IsNotFound(err) {
		return mailOn, inAppOn, nil
	}
	if err != nil {
		return false, false, err
	}
	if meta.SupportsMail && meta.CanOptOutMail {
		mailOn = pref.MailEnabled
	}
	if meta.SupportsInApp && meta.CanOptOutInApp {
		inAppOn = pref.InAppEnabled
	}
	return mailOn, inAppOn, nil
}
