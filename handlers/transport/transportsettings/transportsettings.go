package transportsettings

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/transport"
	"app/guards"
	"app/handlers/transport/transporthttp"
	"app/models"
)

func Index(tab string) web.Handler {
	return func(r *web.Request) *web.Response {
		prop := guards.CurrentProperty(r)
		modes, err := transport.Modes(r, prop)
		if err != nil {
			return web.Fail(err)
		}
		props := inertia.Props{"tab": tab, "base": transporthttp.Base(r) + "/settings/transportation",
			"modes": transporthttp.ModeOptions(modes), "currency": prop.Currency}
		if err := loadTab(r, prop.ID, tab, modes, props); err != nil {
			return web.Fail(err)
		}
		return inertia.Render("Settings/Transportation", props)
	}
}

func loadTab(r *web.Request, propertyID int64, tab string, modes []models.TransportMode, props inertia.Props) error {
	var err error
	switch tab {
	case "routes":
		if props["routes"], err = transport.Routes(r, propertyID, modes); err != nil {
			return err
		}
		if props["fares"], err = transport.FareOptions(r, propertyID); err != nil {
			return err
		}
		props["vehicles"], err = transport.Vehicles(r, propertyID, modes)
	case "fares":
		props["fares"], err = transport.Fares(r, propertyID)
		props["chargeBase"] = transporthttp.Base(r) + "/settings/charge-items"
	case "vehicles":
		props["vehicles"], err = transport.Vehicles(r, propertyID, modes)
	case "crew":
		props["crew"], err = transport.Crew(r, propertyID)
	}
	return err
}
