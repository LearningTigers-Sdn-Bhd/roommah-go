package unitarchives

import (
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/actions/inventory"
	"app/guards"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	unitID, err := r.PathInt("unit")
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	if _, err := inventory.ArchiveUnit(r, prop, models.CurrentUser(r), unitID); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	return web.Redirect("/p/"+prop.Code+"/units").With("status", "Unit archived.")
}

func Destroy(r *web.Request) *web.Response {
	unitID, err := r.PathInt("unit")
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	if _, err := inventory.RestoreUnit(r, prop, models.CurrentUser(r), unitID); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, inventory.ErrUnitNameTaken) {
			return web.Invalid("name", err.Error())
		}
		return web.Fail(err)
	}

	return web.Redirect("/p/"+prop.Code+"/units").With("status", "Unit restored.")
}
