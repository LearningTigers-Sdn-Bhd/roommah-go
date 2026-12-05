package channexwebhooks

import (
	"io"
	"net/http"

	"go.laravel.com/web"

	"app/actions"
	"app/services"
)

func Store(r *web.Request) *web.Response {
	rawBody, err := io.ReadAll(io.LimitReader(r.Request.Body, 2<<20))
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}

	svc := services.From(r)
	secret := ""
	if svc != nil {
		secret = svc.ChannexWebhookSecret
	}
	ts := r.Request.Header.Get("X-Hmac-Timestamp")
	sig := r.Request.Header.Get("X-Hmac-Signature-256")
	if !actions.VerifyChannexWebhookSignature(r, rawBody, ts, sig, secret) {
		return web.JSON(map[string]string{"error": actions.ErrChannexBadSignature.Error()}).WithStatus(http.StatusUnauthorized)
	}

	if err := actions.HandleChannexWebhook(r, rawBody); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"status": "ok"})
}
