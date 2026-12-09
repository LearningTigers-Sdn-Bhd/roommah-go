package guestaimessages

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/aiassistant"
	"app/models"
)

type messageInput struct {
	Thread       string `json:"thread"`
	Text         string `json:"text"`
	Language     string `json:"language"`
	Confirmation string `json:"confirmation"`
}

func (f *messageInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Thread, rule.Max(36)),
		rule.Field(&f.Text, rule.Required, rule.Max(4000)),
		rule.Field(&f.Language, rule.Max(16)),
		rule.Field(&f.Confirmation, rule.Max(6500)),
	)
}

func History(r *web.Request, prop *models.Property, access aiassistant.ThreadAccess) *web.Response {
	history, err := aiassistant.ChatHistory(r, prop, access, r.Header.Get("X-Chat-Thread"))
	if err != nil {
		return chatFailure(err)
	}
	return web.JSON(history).WithHeader("Cache-Control", "no-store")
}

func Answer(r *web.Request, prop *models.Property, access aiassistant.ThreadAccess,
	issue aiassistant.QuoteIssuer, throttle func(string) *web.Response) *web.Response {
	form, err := r.Validate[messageInput]()
	if err != nil {
		return web.Fail(err)
	}
	if strings.TrimSpace(form.Text) == "" {
		return chatFailure(aiassistant.ErrReplyText)
	}
	if throttle != nil {
		if failure := throttle(form.Thread); failure != nil {
			return failure
		}
	}
	if form.Thread == "" {
		thread, err := aiassistant.OpenThread(r, prop, access, form.Language)
		if err != nil {
			return chatFailure(err)
		}
		form.Thread = thread.ID
	}
	reply, err := aiassistant.ReplyInThread(r, prop, aiassistant.ReplyInput{
		ThreadID: form.Thread, Access: access, Text: form.Text, Language: form.Language, IssueQuote: issue,
		Confirmation: form.Confirmation,
	})
	if err != nil {
		return chatFailure(err)
	}
	out := map[string]any{"thread": form.Thread, "text": reply.Text, "cards": reply.Cards}
	if reply.RequestDraft != nil {
		out["draft"] = reply.RequestDraft
		out["confirmation"] = reply.Confirmation
	}
	if reply.GuestRequestID != nil {
		out["request_sent"] = true
	}
	return web.JSON(out).WithHeader("Cache-Control", "no-store")
}

func chatFailure(err error) *web.Response {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, aiassistant.ErrThreadUnavailable):
		status = http.StatusNotFound
	case errors.Is(err, aiassistant.ErrReplyBusy), errors.Is(err, aiassistant.ErrThreadClosed):
		status = http.StatusConflict
	case errors.Is(err, aiassistant.ErrReplyText), errors.Is(err, aiassistant.ErrDraftConfirmation):
		status = http.StatusUnprocessableEntity
	default:
		return web.Fail(err)
	}
	return web.JSON(map[string]string{"message": err.Error()}).WithStatus(status).WithHeader("Cache-Control", "no-store")
}
