package packagepricefixes

import (
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/models"
)

func Preview(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	exID, err := r.PathInt("exception")
	if err != nil {
		return web.Fail(err)
	}
	canChangePrice := guards.HasPermission(r, models.PermReservationsChangePrice)
	preview, err := ledger.PreviewFixPackageNightPrice(r, prop, exID, canChangePrice)
	if err != nil {
		return mapFixPriceErr(err)
	}
	return web.JSON(preview)
}

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	exID, err := r.PathInt("exception")
	if err != nil {
		return web.Fail(err)
	}
	canChangePrice := guards.HasPermission(r, models.PermReservationsChangePrice)
	if err := ledger.FixPackageNightPrice(r, prop, models.CurrentUser(r), exID, canChangePrice); err != nil {
		return mapFixPriceErr(err)
	}
	return web.JSON(map[string]any{"done": 1})
}

func mapFixPriceErr(err error) *web.Response {
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	switch {
	case errors.Is(err, ledger.ErrExceptionNotRetried),
		errors.Is(err, ledger.ErrNotPackageNight),
		errors.Is(err, ledger.ErrFixPricePermission),
		errors.Is(err, ledger.ErrFixPriceBelowInclusions),
		errors.Is(err, ledger.ErrFolioNotOpen), errors.Is(err, ledger.ErrFolioSettledToCityLedger), errors.Is(err, ledger.ErrAuditExceptionStay),
		errors.Is(err, ledger.ErrNightNotFound), errors.Is(err, ledger.ErrNightBeforeGoLive),
		errors.Is(err, ledger.ErrBusinessDateClosed), errors.Is(err, ledger.ErrBusinessDateAuditing), errors.Is(err, ledger.ErrStaleAuditFix):
		return web.JSON(map[string]string{"message": err.Error()}).WithStatus(http.StatusUnprocessableEntity)
	default:
		return web.Fail(err)
	}
}
