package groupfolioreversals

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/handlers/cityledger"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	folioID, err := r.PathInt("folio")
	if err != nil {
		return web.Fail(err)
	}
	lineID, err := r.PathInt("line")
	if err != nil {
		return web.Fail(err)
	}
	if err := ledger.ReverseVoidedCityLedgerLine(r, guards.CurrentProperty(r), models.CurrentUser(r), folioID, lineID); err != nil {
		return cityledger.RespondError("folio", err)
	}
	inertia.Flash(r, "toast", "Folio line reversed.")
	return web.Back()
}
