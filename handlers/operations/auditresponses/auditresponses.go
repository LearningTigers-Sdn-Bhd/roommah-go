package auditresponses

import (
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/actions/access"
	"app/actions/inventory"
	"app/actions/ledger"
)

func Action(err error) *web.Response {
	switch {
	case err == nil:
		return web.JSON(map[string]bool{"done": true})
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, ledger.ErrStaleAuditFix), errors.Is(err, ledger.ErrExceptionNotRetried), errors.Is(err, ledger.ErrAuditExceptionResolved),
		errors.Is(err, ledger.ErrNightNotFound), errors.Is(err, ledger.ErrNightBeforeGoLive), errors.Is(err, ledger.ErrAuditExtensionUnavailable), errors.Is(err, ledger.ErrAuditExceptionStay), errors.Is(err, ledger.ErrReasonRequired), errors.Is(err, ledger.ErrFolioNotOpen), errors.Is(err, ledger.ErrFolioSettledToCityLedger),
		errors.Is(err, ledger.ErrBusinessDateClosed), errors.Is(err, ledger.ErrBusinessDateAuditing), errors.Is(err, ledger.ErrNoFreeUnit),
		errors.Is(err, ledger.ErrStayTransitionInvalid), errors.Is(err, ledger.ErrArrivalNotReached), errors.Is(err, ledger.ErrPolicyFeeChanged),
		errors.Is(err, inventory.ErrInclusionExceedsNightAmount), errors.Is(err, inventory.ErrUnitNotAvailable),
		errors.Is(err, access.ErrInclusiveTaxExceedsAmount):
		return web.JSON(map[string]string{"message": err.Error()}).WithStatus(http.StatusUnprocessableEntity)
	default:
		return web.Fail(err)
	}
}
