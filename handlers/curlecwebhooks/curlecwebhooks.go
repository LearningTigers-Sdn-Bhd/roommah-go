package curlecwebhooks

import (
	"io"
	"net/http"

	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/actions"
	"app/jobs"
	"app/services"
)

func Store(r *web.Request) *web.Response {
	rawBody, err := io.ReadAll(io.LimitReader(r.Request.Body, 1<<20))
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}

	svc := services.From(r)
	secret := ""
	if svc != nil {
		secret = svc.CurlecTestWebhookSecret
	}
	sig := r.Request.Header.Get("X-Razorpay-Signature")
	if !actions.VerifyCurlecSignature(rawBody, sig, secret) {
		return web.JSON(map[string]string{"error": actions.ErrCurlecBadSignature.Error()}).WithStatus(http.StatusBadRequest)
	}

	eventID := r.Request.Header.Get("X-Razorpay-Event-Id")
	stored, err := actions.StoreCurlecWebhookEvent(r, eventID, rawBody)
	if err != nil {
		return web.Fail(err)
	}

	if !stored.Replayed {
		if _, err := queue.Dispatch(r, jobs.ProcessCurlecEvent{EventRowID: stored.EventRowID}); err != nil {
			return web.Fail(err)
		}
	}

	return web.JSON(map[string]any{
		"status":   "ok",
		"event_id": stored.EventID,
		"replayed": stored.Replayed,
	})
}
