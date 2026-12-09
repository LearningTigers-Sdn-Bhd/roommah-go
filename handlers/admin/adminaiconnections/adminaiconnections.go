package adminaiconnections

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/aiassistant"
	"app/models"
)

type StoreConnectionForm struct {
	Name string `json:"name"`
}

func (f *StoreConnectionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
	)
}

func Store(r *web.Request) *web.Response {
	prop, ok, err := findAllowedProperty(r)
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[StoreConnectionForm]()
	if err != nil {
		return web.Fail(err)
	}

	conn, plainToken, err := aiassistant.CreateConnection(r, models.CurrentUser(r), &prop, form.Name)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "aiConnectionToken", map[string]string{
		"name":  conn.Name,
		"token": plainToken,
	})
	inertia.Flash(r, "toast", "Chat API connection created.")
	return web.Redirect("/admin/properties/"+prop.Code+"/chat-api").WithHeader("Cache-Control", "no-store")
}

func Destroy(r *web.Request) *web.Response {
	prop, ok, err := findAllowedProperty(r)
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	connID, err := strconv.ParseInt(r.PathValue("connection"), 10, 64)
	if err != nil || connID <= 0 {
		return web.Abort(http.StatusNotFound)
	}

	revoked, err := aiassistant.RevokeConnection(r, models.CurrentUser(r), &prop, connID)
	if errors.Is(err, aiassistant.ErrConnectionNotFound) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	if !revoked {
		inertia.Flash(r, "toast", "This connection is already revoked.")
		inertia.Flash(r, "toastTone", "error")
		return web.Back()
	}
	inertia.Flash(r, "toast", "Chat API connection revoked.")
	return web.Back()
}

func findAllowedProperty(r *web.Request) (models.Property, bool, error) {
	code := strings.ToUpper(strings.TrimSpace(r.PathValue("code")))
	prop, err := model.Query[models.Property]().WhereEq("code", code).First(r)
	if db.IsNotFound(err) {
		return models.Property{}, false, nil
	}
	if err != nil {
		return models.Property{}, false, err
	}
	allowed, err := aiassistant.IsAllowed(r, &prop, models.AIScopeAPI)
	return prop, allowed, err
}
