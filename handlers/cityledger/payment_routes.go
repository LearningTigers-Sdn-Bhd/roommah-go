package cityledger

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/models"
)

type PaymentRoute struct {
	Property *models.Property
	Company  int64
	Payment  int64
}

func ArPaymentRoute(r *web.Request) (PaymentRoute, error) {
	company, err := r.PathInt("company")
	if err != nil {
		return PaymentRoute{}, err
	}
	payment, err := r.PathInt("payment")
	return PaymentRoute{Property: guards.CurrentProperty(r), Company: company, Payment: payment}, err
}

func PaymentsURL(code string, companyID int64) string {
	return fmt.Sprintf("/p/%s/finance/city-ledger/companies/%d/payments", code, companyID)
}

func RespondPaymentError(field string, err error) *web.Response {
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, ledger.ErrArPaymentMethodUnavailable):
		return web.Invalid("payment_method_id", err.Error())
	case errors.Is(err, ledger.ErrArPaymentReferenceRequired), errors.Is(err, ledger.ErrArPaymentReferenceTooLong):
		return web.Invalid("reference", err.Error())
	case errors.Is(err, ledger.ErrArPaymentDateInFuture):
		return web.Invalid("received_on", err.Error())
	case errors.Is(err, ledger.ErrArPaymentKeyInvalid), errors.Is(err, ledger.ErrArPaymentKeyInUse):
		return web.Invalid("idempotency_key", err.Error())
	case errors.Is(err, ledger.ErrArAllocationReasonRequired), errors.Is(err, ledger.ErrArAllocationReasonTooLong):
		return web.Invalid("reason", err.Error())
	case errors.Is(err, ledger.ErrArPaymentNotAllocatable), errors.Is(err, ledger.ErrArInvoiceNotAllocatable),
		errors.Is(err, ledger.ErrArExceedsInvoiceBalance), errors.Is(err, ledger.ErrArExceedsUnallocated),
		errors.Is(err, ledger.ErrArAllocationAlreadyReversed), errors.Is(err, ledger.ErrArPaymentHasAllocations),
		errors.Is(err, ledger.ErrArPaymentAlreadyVoid):
		return web.Invalid(field, err.Error())
	case errors.Is(err, ledger.ErrAmountInvalid):
		if field == "allocations" {
			return web.Invalid(field, err.Error())
		}
		return web.Invalid("amount", err.Error())
	default:
		return RespondError(field, err)
	}
}
