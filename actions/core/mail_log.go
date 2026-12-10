package core

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

// RecordMailLog returns the delivery reference that the email carries as its mails.DeliveryTag.
func RecordMailLog(
	ctx context.Context,
	propertyID int64,
	stayID *int64,
	recipientKind models.MailRecipientKind,
	recipientUserID *int64,
	emailType string,
	idempotencyKey *string,
	actor *models.User,
) (string, error) {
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
	err := model.Create(ctx, &entry)
	return entry.DeliveryRef, err
}
