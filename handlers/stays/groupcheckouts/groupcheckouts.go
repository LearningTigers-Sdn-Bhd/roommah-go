package groupcheckouts

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/handlers/cityledger"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	groupID, err := r.PathInt("group")
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	preview, err := ledger.GroupCheckOutPreview(r, prop, groupID, guards.HasPermission(r, models.PermCityLedgerInvoice))
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Stays/Groups/CheckOut", inertia.Props{
		"preview":     preview,
		"checkOutUrl": fmt.Sprintf("/p/%s/stay-groups/%d/check-out", prop.Code, groupID),
		"groupUrl":    fmt.Sprintf("/p/%s/stay-groups/%d", prop.Code, groupID),
		"canCollect":  guards.HasPermission(r, models.PermPaymentRecord),
		"canRefund":   guards.HasPermission(r, models.PermPaymentRefund),
		"canTransfer": guards.HasPermission(r, models.PermFolioTransfer),
	})
}

func Store(r *web.Request) *web.Response {
	groupID, err := r.PathInt("group")
	if err != nil {
		return web.Fail(err)
	}
	input, err := r.Bind[ledger.GroupCheckOutInput]()
	if err != nil {
		return web.Fail(err)
	}
	input.CanCollect = guards.HasPermission(r, models.PermPaymentRecord)
	input.CanRefund = guards.HasPermission(r, models.PermPaymentRefund)
	input.CanTransfer = guards.HasPermission(r, models.PermFolioTransfer)
	input.CanSettleMaster = guards.HasPermission(r, models.PermCityLedgerInvoice)
	prop := guards.CurrentProperty(r)
	result, err := ledger.CheckOutStayGroup(r, prop, models.CurrentUser(r), groupID, input)
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, ledger.ErrGroupCheckOutEmpty), errors.Is(err, ledger.ErrGroupRowDuplicate),
		errors.Is(err, ledger.ErrGroupRowNotAvailable), errors.Is(err, ledger.ErrGroupChoiceInvalid),
		errors.Is(err, ledger.ErrGroupPermissionRequired), errors.Is(err, ledger.ErrGroupCannotSettleMaster),
		errors.Is(err, ledger.ErrGroupNoMasterFolio),
		errors.Is(err, ledger.ErrGroupInvalidPayer), errors.Is(err, ledger.ErrOnePaymentAmountChanged),
		errors.Is(err, ledger.ErrAmountInvalid), errors.Is(err, ledger.ErrReferenceRequired),
		errors.Is(err, ledger.ErrMethodNotAvailable), errors.Is(err, ledger.ErrBalanceNotZero),
		errors.Is(err, ledger.ErrFolioNotOpen), errors.Is(err, ledger.ErrNothingToMove),
		errors.Is(err, ledger.ErrCreditNotRefundable), errors.Is(err, ledger.ErrCurlecNotConfigured),
		errors.Is(err, ledger.ErrBusinessDateClosed), errors.Is(err, ledger.ErrBusinessDateAuditing):
		return web.Invalid("check_out", err.Error())
	case err != nil:
		return cityledger.RespondError("check_out", err)
	}
	message := fmt.Sprintf("Checked out %d units and settled %d.", len(result.CheckedOutStayIDs), len(result.SettledStayIDs))
	if result.InvoiceNumber != "" {
		message += " AR invoice " + result.InvoiceNumber + " issued."
	}
	inertia.Flash(r, "toast", message)
	return web.Redirect(fmt.Sprintf("/p/%s/stay-groups/%d/check-out", prop.Code, groupID))
}
