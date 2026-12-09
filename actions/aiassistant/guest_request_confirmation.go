package aiassistant

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

var ErrDraftConfirmation = errors.New("This request confirmation has expired or already been used. Ask for a new draft in the chat.")

type signedDraft struct {
	PropertyID int64
	ThreadID   string
	MessageID  int64
	ExpiresAt  time.Time
	Draft      GuestRequestDraft
}

func signDraft(ctx context.Context, thread models.AIThread, draft GuestRequestDraft) (string, error) {
	id, err := lastUserMessageID(ctx, thread)
	if err != nil {
		return "", err
	}
	raw, err := json.Marshal(signedDraft{thread.PropertyID, thread.ID, id, date.Now(ctx).Add(15 * time.Minute), draft})
	if err != nil {
		return "", err
	}
	return crypt.EncryptString(ctx, string(raw))
}

func verifyDraft(ctx context.Context, thread models.AIThread, token string) (*GuestRequestDraft, error) {
	raw, err := crypt.DecryptString(ctx, token)
	var signed signedDraft
	if err != nil || json.Unmarshal([]byte(raw), &signed) != nil || signed.PropertyID != thread.PropertyID ||
		signed.ThreadID != thread.ID ||
		!date.Now(ctx).Before(signed.ExpiresAt) || thread.Place != models.AIPlaceConciergeStay {
		return nil, ErrDraftConfirmation
	}
	id, err := lastUserMessageID(ctx, thread)
	if err != nil {
		return nil, err
	}
	if id != signed.MessageID {
		return nil, ErrDraftConfirmation
	}
	return &signed.Draft, nil
}

func lastUserMessageID(ctx context.Context, thread models.AIThread) (int64, error) {
	return db.SelectOne[int64](ctx, `
		select coalesce(max(id), 0) from ai_messages where property_id = ? and ai_thread_id = ? and role = 'user'
	`, thread.PropertyID, thread.ID)
}
