package aiassistant

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com"
	"go.laravel.com/cache"
	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/integrations/openai"
	"app/models"
	"app/services"
)

var (
	ErrReplyText = errors.New("Enter a message of 1 to 4000 characters.")
	ErrReplyBusy = errors.New("This chat is already answering a message. Wait a moment and try again.")
)

const replyLockTTL = 2 * time.Minute

type ReplyInput struct {
	ThreadID   string
	Access     ThreadAccess
	Text       string
	Language   string
	IssueQuote QuoteIssuer
	// ConfirmedRequest is a prior draft explicitly accepted by the authenticated guest.
	ConfirmedRequest *GuestRequestDraft
	Confirmation     string
	// OnCompleted runs in the same transaction as the saved reply and usage turn.
	OnCompleted func(context.Context, Reply) error
}

type Reply struct {
	Text           string
	Turn           models.AITurn
	Status         models.AIThreadStatus
	RequestDraft   *GuestRequestDraft
	ProviderFailed bool
	Cards          []ReplyCard
	Confirmation   string
	GuestRequestID *int64
}

// ReplyInThread manages its own transactions. Call it outside a transaction so
// external requests can run while the database connection is free.
func ReplyInThread(ctx context.Context, prop *models.Property, input ReplyInput) (Reply, error) {
	input.Text = strings.TrimSpace(input.Text)
	if n := utf8.RuneCountInString(input.Text); n == 0 || n > 4000 {
		return Reply{}, ErrReplyText
	}
	lock := cache.Lock(fmt.Sprintf("ai-reply:%d:%s", prop.ID, input.ThreadID), replyLockTTL)
	acquired, err := lock.Acquire(ctx)
	if err != nil {
		return Reply{}, err
	}
	if !acquired {
		return Reply{}, ErrReplyBusy
	}
	defer func() {
		releaseCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if _, err := lock.Release(releaseCtx); err != nil {
			laravel.Report(releaseCtx, err)
		}
	}()
	return reply(ctx, prop, input)
}

func reply(ctx context.Context, prop *models.Property, input ReplyInput) (Reply, error) {
	ctx = context.WithoutCancel(ctx)
	runCtx, cancel := context.WithTimeout(ctx, 55*time.Second)
	defer cancel()
	start, err := startReply(runCtx, prop, input)
	if err != nil {
		return Reply{}, err
	}

	if start.confirmation != nil {
		input.ConfirmedRequest = start.confirmation
	}
	turn := RecordTurnInput{Thread: start.thread, Model: "none", Outcome: start.blocked}
	handover := HandoverMessageFor(&start.setting)
	state := agentTurn{property: prop, thread: &start.thread, turn: &turn, handover: handover, input: input}
	text := handover
	if start.blocked == nil {
		text, err = state.reply(runCtx, &start.setting)
	}
	if err != nil && len(state.providerOutput) == 0 {
		return Reply{}, err
	}
	// Give billed usage its own write deadline even if the agent ran out of time.
	finishCtx, cancelFinish := context.WithTimeout(ctx, 10*time.Second)
	defer cancelFinish()
	return state.finishReply(finishCtx, text, err)
}

type replyStart struct {
	thread       models.AIThread
	setting      models.PropertySetting
	blocked      *models.AIOutcome
	confirmation *GuestRequestDraft
}

func startReply(ctx context.Context, prop *models.Property, input ReplyInput) (replyStart, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (replyStart, error) {
		if err := authorizePlace(ctx, prop, input.Access); err != nil {
			return replyStart{}, err
		}
		thread, err := lockThread(ctx, prop.ID, input.ThreadID)
		if err != nil {
			return replyStart{}, err
		}
		if !canAccessThread(thread, input.Access) {
			return replyStart{}, ErrThreadUnavailable
		}
		if thread.Status == models.AIThreadClosed {
			return replyStart{}, ErrThreadClosed
		}
		setting, err := core.EnsurePropertySettings(ctx, prop.ID)
		if err != nil {
			return replyStart{}, err
		}
		blocked, err := BlockedOutcome(ctx, prop)
		if err != nil {
			return replyStart{}, err
		}
		var confirmation *GuestRequestDraft
		if input.Confirmation != "" {
			confirmation, err = verifyDraft(ctx, thread, input.Confirmation)
			if err != nil {
				return replyStart{}, err
			}
		}
		err = saveUserMessageTx(ctx, &thread, input)
		return replyStart{thread: thread, setting: setting, blocked: blocked, confirmation: confirmation}, err
	})
}

func saveUserMessageTx(ctx context.Context, thread *models.AIThread, input ReplyInput) error {
	if thread.Language == nil {
		thread.Language = chatLanguage(input.Language)
	}
	thread.LastMessageAt = date.Now(ctx)
	if _, err := db.Exec(ctx, "update ai_threads set last_message_at = ?, language = ? where property_id = ? and id = ?",
		thread.LastMessageAt, thread.Language, thread.PropertyID, thread.ID); err != nil {
		return err
	}
	return saveChatMessage(ctx, thread, models.AIMessageUser, input.Text)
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
		a.providerFailed = true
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
		a.providerFailed = true
		return "We couldn't send a reply. Try again or contact the property directly.", nil
	}
	if a.thread.Place == models.AIPlaceAPI {
		if a.quoteURL != "" && !keepsLinks(a.quoteURL, text) {
			text += "\n" + a.quoteURL
		}
		return a.checkGuestReply(ctx, gateway, key, text)
	}
	return text, nil
}

func saveChatMessage(ctx context.Context, thread *models.AIThread, role models.AIMessageRole, text string) error {
	message := models.AIMessage{
		PropertyID: thread.PropertyID, AIThreadID: thread.ID, Role: role, Content: text, CreatedAt: date.Now(ctx),
	}
	return model.Create(ctx, &message)
}
