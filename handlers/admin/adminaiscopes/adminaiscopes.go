package adminaiscopes

import (
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/aiassistant"
	"app/models"
)

type UpdateScope struct {
	Allowed *bool `json:"allowed"`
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

	scope, ok := models.ParseAIScope(r.PathValue("scope"))
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Bind[UpdateScope]()
	if err != nil {
		return web.Fail(err)
	}

	if form.Allowed == nil {
		return web.Invalid("allowed", "Choose whether to allow this scope.")
	}
	changed, err := aiassistant.SetScopeAllowed(r, models.CurrentUser(r), &prop, scope, *form.Allowed)
	if err != nil {
		return web.Fail(err)
	}
	if changed {
		if *form.Allowed {
			inertia.Flash(r, "toast", scope.Label()+" allowed.")
		} else {
			inertia.Flash(r, "toast", scope.Label()+" stopped.")
		}
	}
	return web.Back()
}
