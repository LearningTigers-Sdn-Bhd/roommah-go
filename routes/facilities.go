package routes

import (
	"go.laravel.com/routing"

	"app/features"
	"app/guards"
	"app/handlers/events/eventcancellations"
	"app/handlers/events/eventcharges"
	"app/handlers/events/eventcityledgers"
	"app/handlers/events/eventclosures"
	"app/handlers/events/eventconfirmations"
	"app/handlers/events/eventpayments"
	"app/handlers/events/eventreopenings"
	"app/handlers/events/eventreversals"
	"app/handlers/events/events"
	"app/handlers/facilities/activities"
	"app/handlers/facilities/activitycrews"
	"app/handlers/facilities/facilityboats"
	"app/handlers/facilities/facilitybookingquotes"
	"app/handlers/facilities/facilitybookings"
	"app/handlers/facilities/facilitycancellations"
	"app/handlers/facilities/facilityguides"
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
			registerFacilityCrewSettings(route)
			registerFacilityKindSettings(route, "/settings/facilities", "settings.facilities")
			registerFacilityKindSettings(route, "/settings/activities", "settings.activities")
		})
		registerEventRoutes(route)
		route.Middleware(can(models.PermReservationsView)).Group(func(route *routing.Router) {
			route.Get("/stays/{stay}/facilities", stayfacilities.Index).Name("stays.facilities.index")
			route.Get("/activities", activities.Index).Name("activities.index")
		})
		route.Middleware(can(models.PermFacilitiesBook)).Group(func(route *routing.Router) {
			route.Post("/facility-bookings", facilitybookings.Store).Name("facility-bookings.store")
			route.Post("/facility-bookings/quote", facilitybookingquotes.Store).Name("facility-bookings.quote")
			route.Put("/facility-bookings/{booking}", facilitybookings.Update).Name("facility-bookings.update")
			route.Post("/facility-bookings/{booking}/cancellation", facilitycancellations.Store).Name("facility-bookings.cancellation.store")
			route.Put("/activities/{facility}/crew", activitycrews.Update).Name("activities.crew.update")
			route.Middleware(can(models.PermFolioPostCharge)).Post("/facility-bookings/{booking}/posting", facilitypostings.Store).Name("facility-bookings.posting.store")
		})
	})
}

func registerFacilityCrewSettings(route *routing.Router) {
	route.Get("/settings/activities/guides", facilityguides.Index).Name("settings.activities.guides.index")
	route.Post("/settings/activities/guides", facilityguides.Store).Name("settings.activities.guides.store")
	route.Put("/settings/activities/guides/{guide}", facilityguides.Update).Name("settings.activities.guides.update")
	route.Delete("/settings/activities/guides/{guide}", facilityguides.Destroy).Name("settings.activities.guides.destroy")
	route.Get("/settings/activities/boats", facilityboats.Index).Name("settings.activities.boats.index")
	route.Post("/settings/activities/boats", facilityboats.Store).Name("settings.activities.boats.store")
	route.Put("/settings/activities/boats/{boat}", facilityboats.Update).Name("settings.activities.boats.update")
	route.Delete("/settings/activities/boats/{boat}", facilityboats.Destroy).Name("settings.activities.boats.destroy")
}

func registerFacilityKindSettings(route *routing.Router, prefix, name string) {
	route.Get(prefix, facilitysettings.Index).Name(name + ".index")
	route.Post(prefix, facilitysettings.Store).Name(name + ".store")
	route.Put(prefix+"/order", facilityorders.Update).Name(name + ".order.update")
	route.Get(prefix+"/{facility}", facilitysettings.Show).Name(name + ".show")
	route.Put(prefix+"/{facility}", facilitysettings.Update).Name(name + ".update")
	route.Delete(prefix+"/{facility}", facilitysettings.Destroy).Name(name + ".destroy")
	route.Post(prefix+"/{facility}/kind", facilitykinds.Store).Name(name + ".kind.store")
	route.Post(prefix+"/{facility}/sessions", facilitysessions.Store).Name(name + ".sessions.store")
	route.Put(prefix+"/{facility}/sessions/{session}", facilitysessions.Update).Name(name + ".sessions.update")
	route.Delete(prefix+"/{facility}/sessions/{session}", facilitysessions.Destroy).Name(name + ".sessions.destroy")
}

func registerEventRoutes(route *routing.Router) {
	route.Middleware(can(models.PermEventsManage)).Group(func(route *routing.Router) {
		route.Get("/events/new", events.Create).Name("events.create")
		route.Post("/events", events.Store).Name("events.store")
		route.Put("/events/{event}", events.Update).Name("events.update")
		route.Post("/events/{event}/confirmation", eventconfirmations.Store).Name("events.confirmation.store")
		route.Post("/events/{event}/cancellation", eventcancellations.Store).Name("events.cancellation.store")
	})
	route.Middleware(can(models.PermEventsView)).Group(func(route *routing.Router) {
		route.Get("/events", events.Index).Name("events.index")
		route.Get("/events/{event}", events.Show).Name("events.show")
		route.Middleware(can(models.PermFolioPostCharge)).Post("/events/{event}/charges", eventcharges.Store).Name("events.charges.store")
		route.Middleware(can(models.PermPaymentRecord)).Post("/events/{event}/payments", eventpayments.Store).Name("events.payments.store")
		route.Middleware(can(models.PermFolioReverse)).Post("/events/{event}/lines/{line}/reversal", eventreversals.Store).Name("events.lines.reversal.store")
		route.Middleware(can(models.PermFolioClose)).Post("/events/{event}/closure", eventclosures.Store).Name("events.closure.store")
		route.Middleware(can(models.PermFolioReopen)).Post("/events/{event}/reopening", eventreopenings.Store).Name("events.reopening.store")
		route.Middleware(can(models.PermCityLedgerInvoice)).Post("/events/{event}/city-ledger", eventcityledgers.Store).Name("events.city-ledger.store")
	})
}
