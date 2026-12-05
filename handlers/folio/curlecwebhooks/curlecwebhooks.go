package curlecwebhooks

import (
	"io"
	"net/http"

	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/jobs"
	"app/models"
	"app/services"
)

func Store(r *web.Request) *web.Response {
	return store(r, models.GatewayTest)
}

func StoreLive(r *web.Request) *web.Response {
	return store(r, models.GatewayLive)
}

func store(r *web.Request, mode models.GatewayMode) *web.Response {
	rawBody, err := io.ReadAll(io.LimitReader(r.Request.Body, 1<<20))
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}

	_, _, secret := services.From(r).CurlecFor(mode)
	sig := r.Request.Header.Get("X-Razorpay-Signature")
	if !ledger.VerifyCurlecSignature(rawBody, sig, secret) {
		return web.JSON(map[string]string{"error": ledger.ErrCurlecBadSignature.Error()}).WithStatus(http.StatusBadRequest)
	}

	eventID := r.Request.Header.Get("X-Razorpay-Event-Id")
	stored, err := ledger.StoreCurlecWebhookForMode(r, mode, eventID, rawBody)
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
