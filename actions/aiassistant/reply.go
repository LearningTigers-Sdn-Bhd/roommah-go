package aiassistant

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com"
	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/integrations/openai"
	"app/models"
	"app/services"
)

var ErrReplyText = errors.New("Enter a message of 1 to 4000 characters.")

type ReplyInput struct {
	ThreadID   string
	Access     ThreadAccess
	Text       string
	Language   string
	IssueQuote QuoteIssuer
	// ConfirmedRequest is a prior draft explicitly accepted by the authenticated guest.
	ConfirmedRequest *GuestRequestDraft
}

type Reply struct {
	Text         string
	Turn         models.AITurn
	Status       models.AIThreadStatus
	RequestDraft *GuestRequestDraft
}

func ReplyInThread(ctx context.Context, prop *models.Property, input ReplyInput) (Reply, error) {
	input.Text = strings.TrimSpace(input.Text)
	if n := utf8.RuneCountInString(input.Text); n == 0 || n > 4000 {
		return Reply{}, ErrReplyText
	}
	if err := authorizePlace(ctx, prop, input.Access); err != nil {
		return Reply{}, err
	}
	// Record a billed response and its side effects even if the browser disconnects.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 55*time.Second)
	defer cancel()
	return db.TransactionValue(ctx, func(ctx context.Context) (Reply, error) {
		thread, err := threadQuery(prop.ID).WhereEq("id", input.ThreadID).LockForUpdate().First(ctx)
		if db.IsNotFound(err) {
			return Reply{}, ErrThreadUnavailable
		}
		if err != nil {
			return Reply{}, err
		}
		if thread.Place != input.Access.Place || !equalOptionalInt64(thread.StayID, input.Access.StayID) ||
			!equalOptionalInt64(thread.UserID, input.Access.UserID) {
			return Reply{}, ErrThreadUnavailable
		}
		if thread.Status == models.AIThreadClosed {
			return Reply{}, ErrThreadClosed
		}
		return replyLocked(ctx, prop, &thread, input)
	})
}

func replyLocked(ctx context.Context, prop *models.Property, thread *models.AIThread, input ReplyInput) (Reply, error) {
	now := date.Now(ctx)
	if thread.Language == nil {
		thread.Language = chatLanguage(input.Language)
	}
	_, err := db.Exec(ctx, "update ai_threads set last_message_at = ?, language = ? where property_id = ? and id = ?",
		now, thread.Language, prop.ID, thread.ID)
	if err != nil {
		return Reply{}, err
	}
	if err := saveChatMessage(ctx, thread, models.AIMessageUser, input.Text); err != nil {
		return Reply{}, err
	}

	setting, err := core.EnsurePropertySettings(ctx, prop.ID)
	if err != nil {
		return Reply{}, err
	}
	handover := HandoverMessageFor(&setting)
	turn := RecordTurnInput{Thread: *thread, Model: "none"}
	blocked, err := BlockedOutcome(ctx, prop)
	if err != nil {
		return Reply{}, err
	}
	state := agentTurn{property: prop, thread: thread, turn: &turn, handover: handover, input: input}
	text := handover
	if blocked != nil {
		turn.Outcome = blocked
	} else {
		text, err = state.reply(ctx, &setting)
		if err != nil {
			return Reply{}, err
		}
	}
	if err := saveChatMessage(ctx, thread, models.AIMessageAssistant, text); err != nil {
		return Reply{}, err
	}
	recorded, err := RecordTurn(ctx, turn)
	return Reply{Text: text, Turn: recorded, Status: thread.Status, RequestDraft: state.draft}, err
}

func (a *agentTurn) reply(ctx context.Context, setting *models.PropertySetting) (string, error) {
	if !HasKey(setting) {
		return "", ErrThreadUnavailable
	}
	key, err := crypt.DecryptString(ctx, *setting.AIOpenAIKeyEncrypted)
	if err != nil {
		return "", err
	}
	gateway := services.From(ctx).OpenAI
	if gateway == nil {
		a.turn.Outcome = new(models.AIOutcomeFailed)
		return a.handover, nil
	}
	start := time.Now()
	a.turn.Model = gateway.Model()
	text, providerErr, err := a.run(ctx, gateway, key, setting)
	a.turn.DurationMs = int(time.Since(start).Milliseconds())
	if err != nil {
		return "", err
	}
	if providerErr != nil {
		laravel.Report(ctx, providerErr)
		a.turn.Outcome = new(models.AIOutcomeFailed)
		if openai.IsKeyRefused(providerErr) {
			_, err := markKeyFailing(ctx, a.property, setting.AIOpenAIKeyEncrypted)
			return a.handover, err
		}
		return "We couldn't send a reply. Try again or contact the property directly.", nil
	}
	return text, nil
}

func saveChatMessage(ctx context.Context, thread *models.AIThread, role models.AIMessageRole, text string) error {
	message := models.AIMessage{
		PropertyID: thread.PropertyID, AIThreadID: thread.ID, Role: role, Content: text, CreatedAt: date.Now(ctx),
	}
	return model.Create(ctx, &message)
}
