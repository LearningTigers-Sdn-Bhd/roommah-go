package routes

import (
	"go.laravel.com/routing"

	"app/features"
	"app/guards"
	"app/handlers/facilities/facilitybookingquotes"
	"app/handlers/facilities/facilitybookings"
	"app/handlers/facilities/facilitycancellations"
	"app/handlers/facilities/facilitykinds"
	"app/handlers/facilities/facilityorders"
	"app/handlers/facilities/facilitypostings"
	"app/handlers/facilities/facilitysessions"
	"app/handlers/facilities/facilitysettings"
	"app/handlers/stays/stayfacilities"
	"app/models"
)

func registerFacilityRoutes(route *routing.Router) {
	route.Middleware(guards.RequireFeature{Flag: features.Facilities}).Group(func(route *routing.Router) {
		route.Middleware(can(models.PermSettingsManage)).Group(func(route *routing.Router) {
			registerFacilityKindSettings(route, "/settings/facilities", "settings.facilities")
			registerFacilityKindSettings(route, "/settings/activities", "settings.activities")
		})
		route.Middleware(can(models.PermReservationsView)).Get("/stays/{stay}/facilities", stayfacilities.Index).Name("stays.facilities.index")
		route.Middleware(can(models.PermFacilitiesBook)).Group(func(route *routing.Router) {
			route.Post("/facility-bookings", facilitybookings.Store).Name("facility-bookings.store")
			route.Post("/facility-bookings/quote", facilitybookingquotes.Store).Name("facility-bookings.quote")
			route.Put("/facility-bookings/{booking}", facilitybookings.Update).Name("facility-bookings.update")
			route.Post("/facility-bookings/{booking}/cancellation", facilitycancellations.Store).Name("facility-bookings.cancellation.store")
			route.Middleware(can(models.PermFolioPostCharge)).Post("/facility-bookings/{booking}/posting", facilitypostings.Store).Name("facility-bookings.posting.store")
		})
	})
}

func registerFacilityKindSettings(route *routing.Router, prefix, name string) {
	route.Get(prefix, facilitysettings.Index).Name(name + ".index")
	route.Post(prefix, facilitysettings.Store).Name(name + ".store")
	route.Put(prefix+"/order", facilityorders.Update).Name(name + ".order.update")
	route.Get(prefix+"/{facility}", facilitysettings.Show).Name(name + ".show")
	route.Put(prefix+"/{facility}", facilitysettings.Update).Name(name + ".update")
	route.Put(prefix+"/{facility}/kind", facilitykinds.Update).Name(name + ".kind.update")
	route.Post(prefix+"/{facility}/sessions", facilitysessions.Store).Name(name + ".sessions.store")
	route.Put(prefix+"/{facility}/sessions/{session}", facilitysessions.Update).Name(name + ".sessions.update")
	route.Delete(prefix+"/{facility}/sessions/{session}", facilitysessions.Destroy).Name(name + ".sessions.destroy")
}
