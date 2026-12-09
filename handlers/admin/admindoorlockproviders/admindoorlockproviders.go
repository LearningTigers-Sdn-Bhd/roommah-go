package admindoorlockproviders

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/doorlocks"
	"app/models"
)

type UpdateProvidersForm struct {
	TTLock bool `json:"ttlock"`
	ELock  bool `json:"elock"`
}

func Update(r *web.Request) *web.Response {
	code := strings.ToUpper(strings.TrimSpace(r.PathValue("code")))
	prop, err := model.Query[models.Property]().WhereEq("code", code).First(r)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[UpdateProvidersForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := doorlocks.UpdateDoorLockProviders(r, models.CurrentUser(r), &prop, form.TTLock, form.ELock); err != nil {
		if errors.Is(err, doorlocks.ErrNoDoorLockProvider) {
			return web.Invalid("providers", err.Error())
		}
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Door lock providers updated.")
	return web.Back()
}
