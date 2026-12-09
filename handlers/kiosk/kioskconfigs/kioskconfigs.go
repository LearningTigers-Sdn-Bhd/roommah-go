package kioskconfigs

import (
	"go.laravel.com/web"

	"app/actions/kiosk"
	"app/guards"
	"app/handlers/kiosk/kioskapi"
)

func Show(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	settings, err := kiosk.GetSettings(r, prop.ID)
	if err != nil {
		return web.Fail(err)
	}
	return kioskapi.JSON(map[string]any{
		"property_name":        prop.Name,
		"languages":            []string{"en"},
		"key_mode":             settings.KeyMode,
		"walk_in_enabled":      settings.WalkInEnabled,
		"idle_timeout_seconds": settings.IdleTimeoutSeconds,
		"currency":             prop.Currency,
	})
}
