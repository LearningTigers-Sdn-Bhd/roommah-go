package core

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

func RecordMailLog(
	ctx context.Context,
	propertyID int64,
	stayID *int64,
	recipientKind models.MailRecipientKind,
	recipientUserID *int64,
	emailType string,
	idempotencyKey *string,
	actor *models.User,
) error {
	var triggeredBy *int64
	if actor != nil {
		triggeredBy = new(actor.ID)
	}
	now := date.Now(ctx)
	entry := models.MailLog{
		PropertyID:      propertyID,
		StayID:          stayID,
		RecipientKind:   recipientKind,
		RecipientUserID: recipientUserID,
		EmailType:       emailType,
		Status:          models.MailLogQueued,
		IdempotencyKey:  idempotencyKey,
		TriggeredBy:     triggeredBy,
		QueuedAt:        now,
	}
	return model.Create(ctx, &entry)
}
