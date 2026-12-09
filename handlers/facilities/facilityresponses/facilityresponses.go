// Package facilityresponses turns facility and event action results into responses.
package facilityresponses

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/access"
	"app/actions/ledger"
	"app/guards"
)

// staffErrors are refusals staff can act on; they come back as a form error instead of a server error.
var staffErrors = []error{
	ledger.ErrFolioNotOpen, ledger.ErrFolioNotClosed, ledger.ErrBalanceNotZero, ledger.ErrOnlineRefundPending,
	ledger.ErrChargeNotFound, ledger.ErrChargeQuantityInvalid, ledger.ErrChargeAmountInvalid, ledger.ErrChargeOverrideNotAllowed,
	ledger.ErrChargeServiceDateInvalid, ledger.ErrChargeIdempotencyMismatch, ledger.ErrAmountInvalid, ledger.ErrMethodNotAvailable,
	ledger.ErrReferenceRequired, ledger.ErrPaymentKeyConflict, ledger.ErrReceivedOnInFuture, ledger.ErrPurposeInvalid,
	ledger.ErrBusinessDateAuditing, ledger.ErrBusinessDateClosed, ledger.ErrAlreadyReversed, ledger.ErrLineIsChild,
	ledger.ErrLineIsReversal, ledger.ErrPaymentLine, ledger.ErrNationalityRequired, ledger.ErrFolioHasArInvoice,
	ledger.ErrFolioHasEInvoice, ledger.ErrNoCompanyPayer, ledger.ErrDirectBillNotAllowed, ledger.ErrNothingToSettle,
	ledger.ErrNoArBusinessDate, access.ErrDuplicateCode, access.ErrTaxNotFound, access.ErrInclusiveTaxExceedsAmount,
}

// Respond redirects to path with an optional toast, or reports the error on the "facility" field.
func Respond(r *web.Request, err error, path, toast string) *web.Response {
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case ledger.FacilityRefusalCode(err) != "":
		return web.Invalid("facility", err.Error())
	case isStaffError(err):
		return web.Invalid("facility", capitalize(err.Error()))
	case err != nil:
		return web.Fail(err)
	}
	if toast != "" {
		inertia.Flash(r, "toast", toast)
	}
	return web.Redirect(path)
}

func isStaffError(err error) bool {
	for _, known := range staffErrors {
		if errors.Is(err, known) {
			return true
		}
	}
	return false
}

func capitalize(s string) string {
	if s == "" {
		return s
	}
	s = strings.ToUpper(s[:1]) + s[1:]
	if !strings.HasSuffix(s, ".") {
		s += "."
	}
	return s
}

// Base is the property's URL prefix.
func Base(r *web.Request) string { return "/p/" + guards.CurrentProperty(r).Code }

// ID formats a row id for a URL.
func ID(id int64) string { return strconv.FormatInt(id, 10) }
