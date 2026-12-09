package kioskstatus

import (
	"go.laravel.com/web"

	"app/guards"
	"app/handlers/kiosk/kioskapi"
)

func Show(r *web.Request) *web.Response {
	device := guards.CurrentKiosk(r)
	prop := guards.CurrentProperty(r)
	return kioskapi.JSON(map[string]string{
		"kiosk_name":    device.Name,
		"property_name": prop.Name,
	})
}
