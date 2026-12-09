package kiosks

import (
	"net/http"
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/kiosk"
	"app/guards"
	"app/models"
)

type CreateForm struct {
	Name string `json:"name"`
}

func (f *CreateForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
	)
}

func Index(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	devices, settings, err := kiosk.ListDevices(r, prop)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{
		"kiosks":   devices,
		"settings": settings,
	}).WithHeader("Cache-Control", "no-store")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[CreateForm]()
	if err != nil {
		return web.Fail(err)
	}
	if strings.TrimSpace(form.Name) == "" {
		return web.Invalid("name", "Enter a name for this kiosk.")
	}
	prop := guards.CurrentProperty(r)
	created, err := kiosk.CreatePairing(r, prop, models.CurrentUser(r), form.Name)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(created).WithStatus(http.StatusCreated).WithHeader("Cache-Control", "no-store")
}
