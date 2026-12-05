package doorlockunits

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

type LinkUnitForm struct {
	UnitID *int64 `json:"unit_id"`
}

func Update(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	lockID, err := r.PathInt("lock")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Bind[LinkUnitForm]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := actions.LinkDoorLockUnit(r, prop, models.CurrentUser(r), lockID, form.UnitID); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, actions.ErrDoorLockUnitAlreadySet) {
			return web.Invalid("unit_id", err.Error())
		}
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Lock unit assignment updated.")
	return web.Redirect(fmt.Sprintf("/p/%s/settings/door-locks", prop.Code))
}
