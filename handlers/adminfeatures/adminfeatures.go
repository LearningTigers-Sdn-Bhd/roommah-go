package adminfeatures

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type UpdateFeature struct {
	Active bool `json:"active"`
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

	form, err := r.Bind[UpdateFeature]()
	if err != nil {
		return web.Fail(err)
	}

	changed, err := actions.SetPropertyFeature(r, models.CurrentUser(r), &prop, r.PathValue("feature"), form.Active)
	if errors.Is(err, actions.ErrFeatureNotFound) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	if changed {
		inertia.Flash(r, "toast", "Feature flag updated.")
	}
	return web.Back()
}
