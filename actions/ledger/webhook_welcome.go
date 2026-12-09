package ledger

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/actions/core"
	"app/actions/doorlocks"
	"app/events"
	"app/models"
)

func recordStayTransitionWebhook(ctx context.Context, prop *models.Property, stay models.Stay, status models.StayStatus) error {
	switch status {
	case models.StayCheckedIn:
		if err := RecordBookingWebhook(ctx, prop, stay, models.WebhookStayCheckedIn); err != nil || stay.TestBooking {
			return err
		}
		hasListeners, err := core.HasWebhookSubscribers(ctx, prop.ID, models.WebhookStayWelcomeReady)
		if err != nil || !hasListeners {
			return err
		}
		return event.Dispatch(ctx, events.StayWebhookWelcomeNeeded{PropertyID: prop.ID, StayID: stay.ID})
	case models.StayCheckedOut:
		return RecordBookingWebhook(ctx, prop, stay, models.WebhookStayCheckedOut)
	case models.StayCancelled:
		return RecordBookingWebhook(ctx, prop, stay, models.WebhookBookingCancelled)
	case models.StayNoShow:
		return RecordBookingWebhook(ctx, prop, stay, models.WebhookBookingNoShow)
	default:
		return nil
	}
}

func RecordStayWelcomeWebhook(ctx context.Context, propertyID, stayID int64) (time.Duration, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (time.Duration, error) {
		stay, err := LockStay(ctx, propertyID, stayID)
		if db.IsNotFound(err) {
			return 0, nil
		}
		if err != nil || stay.Status != models.StayCheckedIn || stay.CheckedInAt == nil || stay.TestBooking {
			return 0, err
		}
		sent, err := db.Table("stays").WhereEq("property_id", propertyID).WhereEq("id", stayID).WhereNotNull("webhook_welcome_at").Exists(ctx)
		if err != nil || sent {
			return 0, err
		}
		prop, err := model.Find[models.Property](ctx, propertyID)
		if err != nil {
			return 0, err
		}

		code := doorlocks.DecryptStayActivePasscode(ctx, &prop, stay)
		now := date.Now(ctx)
		remaining := stay.CheckedInAt.Add(20 * time.Minute).Sub(now)
		if code.Code == "" && remaining > 0 {
			return min(time.Minute, remaining), nil
		}
		data, err := welcomeWebhookData(ctx, &prop, stay, code.Code)
		if err != nil {
			return 0, err
		}
		if err := recordBookingWebhook(ctx, &prop, stay, models.WebhookStayWelcomeReady, data); err != nil {
			return 0, err
		}
		_, err = db.Table("stays").WhereEq("property_id", propertyID).WhereEq("id", stayID).
			Update(ctx, db.Values{"webhook_welcome_at": now})
		return 0, err
	})
}

func welcomeWebhookData(ctx context.Context, prop *models.Property, stay models.Stay, code string) (map[string]any, error) {
	url, err := core.BuildGuestConciergeURL(ctx, prop, stay.ID)
	if err != nil {
		return nil, err
	}
	guest, err := model.Query[models.Guest]().WhereEq("property_id", prop.ID).WhereEq("id", stay.GuestID).First(ctx)
	if err != nil {
		return nil, err
	}
	var unitName *string
	if stay.UnitID != nil {
		unit, err := model.Query[models.Unit]().WhereEq("property_id", prop.ID).WhereEq("id", *stay.UnitID).First(ctx)
		if err != nil {
			return nil, err
		}
		unitName = &unit.Name
	}
	return map[string]any{
		"url": url, "room": unitName, "guest": core.WebhookGuest(guest), "pin": core.TrimOptional(&code),
	}, nil
}
