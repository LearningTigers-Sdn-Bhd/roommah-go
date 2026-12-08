package cityledger

import (
	"errors"
	"net/http"

	"go.laravel.com/web"

	"app/actions/access"
	"app/actions/ledger"
	"app/guards"
	"app/models"
)

func OldSystemCompany(r *web.Request) (models.Company, *web.Response) {
	id, err := r.PathInt("company")
	if err != nil || id <= 0 {
		return models.Company{}, web.Abort(http.StatusNotFound)
	}
	company, err := access.FindCompany(r, guards.CurrentProperty(r).ID, id)
	if err != nil {
		return models.Company{}, RespondError("company", err)
	}
	if !guards.HasPermission(r, models.PermFolioManual) {
		return models.Company{}, web.Abort(http.StatusForbidden)
	}
	return company, nil
}

func RespondOldSystemError(err error) *web.Response {
	switch {
	case errors.Is(err, ledger.ErrOldInvoiceDate):
		return web.Invalid("issued_on", err.Error())
	case errors.Is(err, ledger.ErrOldInvoiceDue):
		return web.Invalid("due_on", err.Error())
	case errors.Is(err, ledger.ErrOldInvoiceNumber), errors.Is(err, ledger.ErrOldInvoiceNumberTaken):
		return web.Invalid("number", err.Error())
	case errors.Is(err, ledger.ErrOldCreditDate):
		return web.Invalid("received_on", err.Error())
	case errors.Is(err, ledger.ErrOldSystemReason):
		return web.Invalid("reason", err.Error())
	case errors.Is(err, ledger.ErrArPaymentKeyInvalid), errors.Is(err, ledger.ErrArPaymentKeyInUse):
		return web.Invalid("idempotency_key", err.Error())
	case errors.Is(err, ledger.ErrArPaymentReferenceRequired), errors.Is(err, ledger.ErrArPaymentReferenceTooLong):
		return web.Invalid("reference", err.Error())
	case errors.Is(err, ledger.ErrMigrationWindowClosed), errors.Is(err, ledger.ErrOldSystemCompanyUnavailable),
		errors.Is(err, ledger.ErrOldSystemMethodUnavailable):
		return web.Invalid("old_system", err.Error())
	default:
		return RespondError("old_system", err)
	}
}
