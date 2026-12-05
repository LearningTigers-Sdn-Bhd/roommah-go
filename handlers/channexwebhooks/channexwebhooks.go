package channexwebhooks

import (
	"io"
	"net/http"

	"go.laravel.com/web"

	"app/actions/channels"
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
	if !channels.VerifyChannexWebhookSignature(r, rawBody, ts, sig, secret) {
		return web.JSON(map[string]string{"error": channels.ErrChannexBadSignature.Error()}).WithStatus(http.StatusUnauthorized)
	}

	if err := channels.HandleChannexWebhook(r, rawBody); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"status": "ok"})
}
