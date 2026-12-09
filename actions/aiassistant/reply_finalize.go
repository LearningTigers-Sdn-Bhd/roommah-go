package aiassistant

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/actions/booking"
	"app/models"
)

func (a *agentTurn) finishReply(ctx context.Context, text string, replyErr error) (Reply, error) {
	billed := len(a.providerOutput) != 0
	reply, err := db.TransactionValue(ctx, func(ctx context.Context) (Reply, error) {
		thread, err := lockThread(ctx, a.thread.PropertyID, a.thread.ID)
		if err != nil {
			return Reply{}, err
		}
		if thread.Status == models.AIThreadClosed && replyErr == nil {
			replyErr = ErrThreadClosed
		}
		replyErr = a.saveReplyMessagesTx(ctx, text, replyErr)
		if replyErr != nil {
			if !billed {
				return Reply{}, nil
			}
			a.turn.Outcome = new(models.AIOutcomeFailed)
		}
		turn, err := RecordTurn(ctx, *a.turn)
		if err != nil && billed {
			// The RecordTurn savepoint rolled back. Preserve usage if the cap warning failed.
			replyErr = errors.Join(replyErr, err)
			a.turn.Outcome = new(models.AIOutcomeFailed)
			turn, err = recordTurnTx(ctx, *a.turn, date.Now(ctx))
		}
		result := Reply{Text: text, Turn: turn, Status: thread.Status, RequestDraft: a.draft,
			ProviderFailed: a.providerFailed, Cards: a.cards, GuestRequestID: a.guestRequestID}
		if err == nil && replyErr == nil && a.draft != nil {
			result.Confirmation, err = signDraft(ctx, thread, *a.draft)
		}
		if err == nil && replyErr == nil && a.quoteID != 0 {
			err = booking.LinkConciergeQuoteTx(ctx, a.quoteID, turn)
		}
		if err == nil && a.input.OnCompleted != nil {
			result.ProviderFailed = result.ProviderFailed || replyErr != nil
			err = a.input.OnCompleted(ctx, result)
		}
		return result, err
	})
	if err == nil && reply.Turn.ID != 0 && a.input.OnCompleted != nil && replyErr != nil {
		return reply, nil
	}
	if problem := errors.Join(replyErr, err); problem != nil {
		return Reply{}, problem
	}
	return reply, nil
}

func (a *agentTurn) saveReplyMessagesTx(ctx context.Context, text string, replyErr error) error {
	// Isolate message writes so a failed insert cannot roll back usage or other responses.
	for _, output := range a.providerOutput {
		if err := db.Transaction(ctx, func(ctx context.Context) error {
			return saveProviderOutput(ctx, a.thread, output)
		}); err != nil {
			replyErr = errors.Join(replyErr, err)
		}
	}
	if replyErr != nil {
		return replyErr
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		return saveChatMessage(ctx, a.thread, models.AIMessageAssistant, text)
	})
}

func saveProviderOutput(ctx context.Context, thread *models.AIThread, raw []json.RawMessage) error {
	payload, err := json.Marshal(raw)
	if err != nil {
		return fmt.Errorf("encode AI provider output: %w", err)
	}
	_, err = db.Exec(ctx, `
		insert into ai_messages(property_id, ai_thread_id, role, raw_payload, created_at)
		values (?, ?, ?, ?::jsonb, ?)
	`, thread.PropertyID, thread.ID, models.AIMessageProvider, string(payload), date.Now(ctx))
	return err
}
