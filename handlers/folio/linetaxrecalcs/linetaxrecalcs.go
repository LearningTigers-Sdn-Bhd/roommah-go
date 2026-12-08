package linetaxrecalcs

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/models"
)

type storePayload struct {
	ReasonOption   string `json:"reason_option"`
	ReasonDetails  string `json:"reason_details"`
	Reason         string `json:"reason"`
	IdempotencyKey string `json:"idempotency_key"`
}

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}
	lineID, err := r.PathInt("line")
	if err != nil {
		return web.Fail(err)
	}
	payload, err := r.Bind[storePayload]()
	if err != nil {
		return web.Fail(err)
	}
	reason := models.ResolveManualReasonText(models.ManualFolioReason(strings.TrimSpace(payload.ReasonOption)), payload.ReasonDetails, payload.Reason)
	res, err := ledger.RecalculateLineTax(r, prop, models.CurrentUser(r), stayID, lineID, reason, payload.IdempotencyKey)
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, ledger.ErrManualReasonRequired), errors.Is(err, ledger.ErrManualBatchKeyMismatch),
		errors.Is(err, ledger.ErrNetAmountChanged), errors.Is(err, ledger.ErrTaxUnchanged),
		errors.Is(err, ledger.ErrFolioNotOpen), errors.Is(err, ledger.ErrLineIsChild),
		errors.Is(err, ledger.ErrLineIsReversal), errors.Is(err, ledger.ErrPaymentLine),
		errors.Is(err, ledger.ErrAlreadyReversed), errors.Is(err, ledger.ErrLineHasDiscount),
		errors.Is(err, ledger.ErrBusinessDateClosed), errors.Is(err, ledger.ErrBusinessDateAuditing):
		return web.Invalid("line", err.Error())
	case err != nil:
		return web.Fail(err)
	}
	if !res.Replayed {
		inertia.Flash(r, "toast", "Line taxes recalculated.")
	}
	return web.Redirect(fmt.Sprintf("/p/%s/stays/%d/folio", prop.Code, stayID))
}
