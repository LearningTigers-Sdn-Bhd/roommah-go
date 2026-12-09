package routes

import (
	"slices"

	"go.laravel.com/web"

	"app/actions/transport"
	"app/guards"
	"app/models"
)

func transportNav(r *web.Request, base string) []navItemProp {
	modes, err := transport.Modes(r, guards.CurrentProperty(r))
	if err != nil || len(modes) == 0 {
		return nil
	}
	var items []navItemProp
	if guards.HasPermission(r, models.PermReservationsView) {
		if slices.Contains(modes, models.TransportBoat) {
			items = append(items, navItemProp{Label: "Boat trips", Area: "Today", Href: base + "/boats"})
		}
		if slices.Contains(modes, models.TransportRoad) {
			items = append(items, navItemProp{Label: "Transfers", Area: "Today", Href: base + "/transfers"})
		}
	}
	if guards.HasPermission(r, models.PermSettingsManage) {
		items = append(items, navItemProp{Label: "Transportation", Area: "Settings", Href: base + "/settings/transportation"})
	}
	return items
}
