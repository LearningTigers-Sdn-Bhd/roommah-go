package lineedits

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/models"
)

type editPayload struct {
	Description    string  `json:"description"`
	Amount         string  `json:"amount"`
	Quantity       int     `json:"quantity"`
	TaxIDs         []int64 `json:"tax_ids"`
	ReasonOption   string  `json:"reason_option"`
	ReasonDetails  string  `json:"reason_details"`
	Reason         string  `json:"reason"`
	IdempotencyKey string  `json:"idempotency_key"`
}

func Preview(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}
	lineID, err := r.PathInt("line")
	if err != nil {
		return web.Fail(err)
	}
	payload, err := r.Bind[editPayload]()
	if err != nil {
		return web.Fail(err)
	}
	amt, err := numeric.Parse(strings.TrimSpace(payload.Amount))
	if err != nil {
		return web.Invalid("amount", ledger.ErrChargeAmountInvalid.Error())
	}
	preview, err := ledger.PreviewEditFolioLine(r, prop, stayID, lineID, ledger.EditFolioLineInput{
		Description: payload.Description, UnitAmount: amt, Quantity: payload.Quantity, TaxIDs: payload.TaxIDs,
	})
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case isEditLineError(err):
		return web.Invalid("line", err.Error())
	case err != nil:
		return web.Fail(err)
	}
	return web.JSON(preview)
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
	payload, err := r.Bind[editPayload]()
	if err != nil {
		return web.Fail(err)
	}
	amt, err := numeric.Parse(strings.TrimSpace(payload.Amount))
	if err != nil {
		return web.Invalid("amount", ledger.ErrChargeAmountInvalid.Error())
	}
	res, err := ledger.EditFolioLine(r, prop, models.CurrentUser(r), stayID, lineID, ledger.EditFolioLineInput{
		Description: payload.Description, UnitAmount: amt, Quantity: payload.Quantity, TaxIDs: payload.TaxIDs,
		ReasonOption:  models.ManualFolioReason(strings.TrimSpace(payload.ReasonOption)),
		ReasonDetails: payload.ReasonDetails, Reason: payload.Reason, IdempotencyKey: payload.IdempotencyKey,
	})
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case isEditLineError(err):
		return web.Invalid("line", err.Error())
	case err != nil:
		return web.Fail(err)
	}
	if !res.Replayed {
		inertia.Flash(r, "toast", "Line edited.")
	}
	return web.Redirect(fmt.Sprintf("/p/%s/stays/%d/folio", prop.Code, stayID))
}

func isEditLineError(err error) bool {
	for _, target := range []error{
		ledger.ErrManualReasonRequired, ledger.ErrManualBatchKeyMismatch, ledger.ErrNothingChanged,
		ledger.ErrEditInvalid, ledger.ErrNightLineUseChangePrice, ledger.ErrChargeQuantityInvalid,
		ledger.ErrChargeAmountInvalid, ledger.ErrTaxNotAvailable, ledger.ErrFolioNotOpen,
		ledger.ErrLineIsChild, ledger.ErrLineIsReversal, ledger.ErrPaymentLine, ledger.ErrAlreadyReversed,
		ledger.ErrLineHasDiscount, ledger.ErrBusinessDateClosed, ledger.ErrBusinessDateAuditing,
	} {
		if errors.Is(err, target) {
			return true
		}
	}
	return false
}
