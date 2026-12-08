package cityledger

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/models"
)

func InvoiceURL(code string, id int64) string {
	return fmt.Sprintf("/p/%s/finance/city-ledger/invoices/%d", code, id)
}

func FolioURL(code string, folio models.Folio) string {
	switch {
	case folio.MasterStayGroupID != nil:
		return fmt.Sprintf("/p/%s/stay-groups/%d/folios", code, *folio.MasterStayGroupID)
	case folio.ThirdPartyStayGroupID != nil:
		return fmt.Sprintf("/p/%s/stay-groups/%d/folios", code, *folio.ThirdPartyStayGroupID)
	case folio.StayID != nil:
		return fmt.Sprintf("/p/%s/stays/%d/folio", code, *folio.StayID)
	default:
		return ""
	}
}

func RespondError(field string, err error) *web.Response {
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, ledger.ErrAmountInvalid), errors.Is(err, ledger.ErrCreditExceedsBalance):
		return web.Invalid("amount", err.Error())
	case errors.Is(err, ledger.ErrCreditReasonRequired):
		return web.Invalid("reason", err.Error())
	case errors.Is(err, ledger.ErrFolioNotOpen), errors.Is(err, ledger.ErrFolioNotClosed), errors.Is(err, ledger.ErrFolioHasArInvoice),
		errors.Is(err, ledger.ErrBalanceNotZero), errors.Is(err, ledger.ErrFolioHasEInvoice), errors.Is(err, ledger.ErrOnlineRefundPending),
		errors.Is(err, ledger.ErrNoCompanyPayer), errors.Is(err, ledger.ErrDirectBillNotAllowed), errors.Is(err, ledger.ErrNothingToSettle),
		errors.Is(err, ledger.ErrUnitsInHouse), errors.Is(err, ledger.ErrFolioReceivesScheduledCharges), errors.Is(err, ledger.ErrNoArBusinessDate),
		errors.Is(err, ledger.ErrCityLedgerReversalRequired),
		errors.Is(err, ledger.ErrBusinessDateClosed), errors.Is(err, ledger.ErrBusinessDateAuditing), errors.Is(err, ledger.ErrArInvoiceNotVoidable),
		errors.Is(err, ledger.ErrArInvoiceHasAllocations), errors.Is(err, ledger.ErrArInvoiceAlreadyVoid), errors.Is(err, ledger.ErrNoLiveArInvoice), errors.Is(err, ledger.ErrNotAnOpenInvoice),
		errors.Is(err, ledger.ErrAlreadyReversed), errors.Is(err, ledger.ErrLineIsReversal), errors.Is(err, ledger.ErrPaymentLine), errors.Is(err, ledger.ErrLineIsChild):
		return web.Invalid(field, err.Error())
	default:
		return web.Fail(err)
	}
}
