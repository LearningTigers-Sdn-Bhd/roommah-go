package groupfolioclosures

import (
	"context"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/handlers/cityledger"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	return change(r, ledger.CloseFolioByID, "closed")
}

func Destroy(r *web.Request) *web.Response {
	return change(r, ledger.ReopenFolioByID, "reopened")
}

func change(r *web.Request, action func(context.Context, *models.Property, *models.User, int64) (models.Folio, error), verb string) *web.Response {
	id, err := r.PathInt("folio")
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	folio, err := action(r, prop, models.CurrentUser(r), id)
	if err != nil {
		return cityledger.RespondError("folio", err)
	}
	inertia.Flash(r, "toast", "Folio "+verb+".")
	return web.Redirect(cityledger.FolioURL(prop.Code, folio))
}
