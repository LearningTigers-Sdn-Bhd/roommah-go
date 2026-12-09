package kiosksettings

import (
	"errors"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/kiosk"
	"app/guards"
	"app/models"
)

type SettingsForm struct {
	WalkInEnabled      bool `json:"walk_in_enabled"`
	IdleTimeoutSeconds int  `json:"idle_timeout_seconds"`
}

func (f *SettingsForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.IdleTimeoutSeconds, rule.Required, rule.Min(15), rule.Max(600)),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[SettingsForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	updated, err := kiosk.UpdateSettings(r, prop, models.CurrentUser(r), form.WalkInEnabled, form.IdleTimeoutSeconds)
	if errors.Is(err, kiosk.ErrIdleTimeoutRange) {
		return web.Invalid("idle_timeout_seconds", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"settings": updated}).WithHeader("Cache-Control", "no-store")
}
