package aiapimessages

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/aiassistant"
	"app/guards"
	"app/models"
)

type messageInput struct {
	Channel   models.AIChannel `json:"channel"`
	Thread    string           `json:"thread"`
	Message   string           `json:"message"`
	GuestName string           `json:"guest_name"`
}

func (f *messageInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Channel, rule.Required, rule.In("whatsapp", "instagram", "messenger", "telegram", "other")),
		rule.Field(&f.Thread, rule.Required, rule.Max(255)),
		rule.Field(&f.Message, rule.Required, rule.Max(2000)),
		rule.Field(&f.GuestName, rule.Max(100)),
	)
}

func Store(r *web.Request) *web.Response {
	token := guards.CurrentAPIToken(r)
	connection, err := aiassistant.APIConnectionFor(r, token)
	if db.IsNotFound(err) {
		return failure(http.StatusUnauthorized, "unauthorized", "Use a token issued for an active Chat API connection.")
	}
	if err != nil {
		return web.Fail(err)
	}
	if throttle := guards.LimitAIChat(r, fmt.Sprintf("ai-api:%d:%d", token.PropertyID, connection.ID), 60, time.Minute); throttle != nil {
		return throttle
	}
	prop, err := model.Query[models.Property]().WhereEq("id", token.PropertyID).First(r)
	if err != nil {
		return web.Fail(err)
	}
	on, err := aiassistant.IsOn(r, &prop, models.AIScopeAPI)
	if err != nil {
		return web.Fail(err)
	}
	if !on {
		return failure(http.StatusNotFound, "ai_unavailable", "Chat API is unavailable for this property. Ask the property administrator to check its Chat API access and OpenAI key.")
	}
	return guards.WithChatAPIReplay(r, func(store func(context.Context, *web.Response) error) *web.Response {
		return answer(r, &prop, connection, store)
	})
}

func answer(r *web.Request, prop *models.Property, connection models.AIConnection, store func(context.Context, *web.Response) error) *web.Response {
	form, err := r.Validate[messageInput]()
	if err != nil || strings.TrimSpace(form.Thread) == "" || strings.TrimSpace(form.Message) == "" {
		return failure(http.StatusUnprocessableEntity, "invalid_fields", "Send a supported channel, a thread ID of up to 255 characters, and a message of up to 2,000 characters. Guest name may be up to 100 characters.")
	}
	message := aiassistant.APIMessage{Channel: form.Channel, Reference: form.Thread, Text: form.Message, GuestName: form.GuestName}
	var completed func(context.Context, aiassistant.Reply) error
	if store != nil {
		completed = func(ctx context.Context, reply aiassistant.Reply) error {
			return store(ctx, responseFor(reply))
		}
	}
	reply, err := aiassistant.AnswerAPIMessage(r, prop, connection, message, aiassistant.ConciergeQuoteIssuer(prop), completed)
	switch {
	case errors.Is(err, aiassistant.ErrReplyBusy), errors.Is(err, aiassistant.ErrThreadClosed):
		return failure(http.StatusConflict, "chat_busy", "This chat changed while answering. Wait a moment and retry the message.")
	case errors.Is(err, aiassistant.ErrThreadUnavailable):
		return failure(http.StatusNotFound, "ai_unavailable", "Chat API access has changed. Ask the property administrator to check this connection.")
	case err != nil:
		return web.Fail(err)
	default:
		return responseFor(reply)
	}
}

func responseFor(reply aiassistant.Reply) *web.Response {
	if reply.ProviderFailed {
		return failure(http.StatusServiceUnavailable, "ai_failed", "The assistant could not answer. Send a new message or contact the property directly.")
	}
	// A struct keeps field order fixed, so a replay matches the original bytes.
	return web.JSON(struct {
		ThreadID  string `json:"thread_id"`
		Reply     string `json:"reply"`
		Escalated bool   `json:"escalated"`
	}{reply.Turn.AIThreadID, reply.Text, reply.Turn.Outcome == models.AIOutcomeEscalated})
}

func failure(status int, code, message string) *web.Response {
	return web.JSON(map[string]any{"error": map[string]string{"code": code, "message": message}}).WithStatus(status)
}
