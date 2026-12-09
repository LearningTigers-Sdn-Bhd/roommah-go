package aiassistant

import (
	"context"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

var ErrContactGuestInactive = errors.New("Choose a current guest profile. Archived and merged guests cannot be linked.")

func LinkAIContactToGuest(ctx context.Context, prop *models.Property, actor *models.User, contactID, guestID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		// Guest merges hold the same guest lock before they change contact links.
		guest, err := model.Query[models.Guest]().WhereEq("property_id", prop.ID).
			WhereEq("id", guestID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if guest.IsAnonymized() || guest.MergedIntoID != nil {
			return ErrContactGuestInactive
		}
		return setContactGuestTx(ctx, prop.ID, actor, contactID, &guest.ID)
	})
}

func UnlinkAIContact(ctx context.Context, prop *models.Property, actor *models.User, contactID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		return setContactGuestTx(ctx, prop.ID, actor, contactID, nil)
	})
}

func setContactGuestTx(ctx context.Context, propertyID int64, actor *models.User, contactID int64, guestID *int64) error {
	contact, err := model.Query[models.AIContact]().WhereEq("property_id", propertyID).
		WhereEq("id", contactID).LockForUpdate().First(ctx)
	if err != nil || equalOptionalInt64(contact.GuestID, guestID) {
		return err
	}
	if _, err := db.Exec(ctx, "update ai_contacts set guest_id = ? where property_id = ? and id = ?", guestID, propertyID, contactID); err != nil {
		return err
	}
	event := "ai-assistant.contact-linked"
	if guestID == nil {
		event = "ai-assistant.contact-unlinked"
	}
	return core.LogActivity(ctx, &propertyID, actor, event, "ai_contact", contactID, map[string]any{
		"guest_id": guestID, "previous_guest_id": contact.GuestID,
	})
}
