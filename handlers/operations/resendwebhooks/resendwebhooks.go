// Package resendwebhooks receives email delivery events from Resend.
package resendwebhooks

import (
	"io"
	"net/http"

	"go.laravel.com/web"

	"app/actions/core"
	"app/services"
)

// Store answers 200 for every signed event, because Resend retries any other answer.
func Store(r *web.Request) *web.Response {
	body, err := io.ReadAll(io.LimitReader(r.Request.Body, 1<<20))
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	header := r.Request.Header
	if !core.VerifyResendSignature(r, body, header.Get("svix-id"), header.Get("svix-timestamp"), header.Get("svix-signature"), services.From(r).ResendWebhookSecret) {
		return web.JSON(map[string]string{"error": "invalid signature"}).WithStatus(http.StatusUnauthorized)
	}
	if err := core.RecordMailDelivery(r, body); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]string{"status": "ok"})
}
