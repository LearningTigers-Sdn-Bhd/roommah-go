package routes

import (
	"go.laravel.com/routing"

	"app/features"
	"app/guards"
	"app/handlers/transport/boatcancellations"
	"app/handlers/transport/boatmoves"
	"app/handlers/transport/boatresets"
	"app/handlers/transport/boatsailings"
	"app/handlers/transport/staytransport"
	"app/handlers/transport/transportboards"
	"app/handlers/transport/transportcrew"
	"app/handlers/transport/transportdepartures"
	"app/handlers/transport/transportfares"
	"app/handlers/transport/transportjobs"
	"app/handlers/transport/transportjobticks"
	"app/handlers/transport/transportmanifests"
	"app/handlers/transport/transportnotes"
	"app/handlers/transport/transportroutes"
	"app/handlers/transport/transportsettings"
	"app/handlers/transport/transportticks"
	"app/handlers/transport/transportvehicles"
	"app/handlers/transport/vanassignments"
	"app/models"
)

func registerTransportation(route *routing.Router) {
	registerTransportSettings(route)
	route.Prefix("/stays/{stay}/transport").Where("stay", routing.Number).
		Middleware(guards.RequireTransportation{}).Group(func(route *routing.Router) {
		route.Get("", staytransport.Index).Middleware(can(models.PermReservationsView)).Name("stays.transport.index")
		route.Middleware(can(models.PermReservationsManage)).Group(func(route *routing.Router) {
			route.Put("/{mode}/{direction}", staytransport.Update).Name("stays.transport.update")
			route.Delete("/{mode}/{direction}", staytransport.Destroy).Name("stays.transport.destroy")
		})
	})
	registerBoatBoard(route)
	registerTransferBoard(route)
	route.Prefix("/transport").Middleware(guards.RequireTransportation{}, can(models.PermReservationsManage)).Group(func(route *routing.Router) {
		route.Post("/jobs", transportjobs.Store).Name("transport.jobs.store")
		route.Put("/jobs/{run}", transportjobs.Update).Where("run", routing.Number).Name("transport.jobs.update")
		route.Delete("/jobs/{run}", transportjobs.Destroy).Where("run", routing.Number).Name("transport.jobs.destroy")
		route.Put("/jobs/{run}/done", transportjobticks.Update).Where("run", routing.Number).Name("transport.jobs.done")
		route.Put("/legs/{leg}/tick", transportticks.Update).Where("leg", routing.Number).Name("transport.legs.tick")
		route.Put("/legs/{leg}/note", transportnotes.Update).Where("leg", routing.Number).Name("transport.legs.note")
	})
}

func registerTransportSettings(route *routing.Router) {
	route.Prefix("/settings/transportation").Middleware(guards.RequireTransportation{}, can(models.PermSettingsManage)).Group(func(route *routing.Router) {
		route.Get("", transportsettings.Index("routes")).Name("settings.transportation.index")
		route.Get("/routes", transportsettings.Index("routes")).Name("settings.transportation.routes.index")
		route.Post("/routes", transportroutes.Store).Name("settings.transportation.routes.store")
		route.Prefix("/routes/{route}").Where("route", routing.Number).Group(func(route *routing.Router) {
			route.Get("", transportroutes.Show).Name("settings.transportation.routes.show")
			route.Put("", transportroutes.Update).Name("settings.transportation.routes.update")
			route.Delete("", transportroutes.Destroy).Name("settings.transportation.routes.destroy")
			route.Post("/departures", transportdepartures.Store).Name("settings.transportation.departures.store")
			route.Put("/departures/{departure}", transportdepartures.Update).Where("departure", routing.Number).Name("settings.transportation.departures.update")
			route.Delete("/departures/{departure}", transportdepartures.Destroy).Where("departure", routing.Number).Name("settings.transportation.departures.destroy")
		})
		route.Get("/fares", transportsettings.Index("fares")).Name("settings.transportation.fares.index")
		route.Post("/fares", transportfares.Store).Name("settings.transportation.fares.store")
		route.Put("/fares/{fare}", transportfares.Update).Where("fare", routing.Number).Name("settings.transportation.fares.update")
		route.Get("/vehicles", transportsettings.Index("vehicles")).Name("settings.transportation.vehicles.index")
		route.Post("/vehicles", transportvehicles.Store).Name("settings.transportation.vehicles.store")
		route.Put("/vehicles/{vehicle}", transportvehicles.Update).Where("vehicle", routing.Number).Name("settings.transportation.vehicles.update")
		route.Delete("/vehicles/{vehicle}", transportvehicles.Destroy).Where("vehicle", routing.Number).Name("settings.transportation.vehicles.destroy")
		route.Get("/crew", transportsettings.Index("crew")).Name("settings.transportation.crew.index")
		route.Post("/crew", transportcrew.Store).Name("settings.transportation.crew.store")
		route.Put("/crew/{crew}", transportcrew.Update).Where("crew", routing.Number).Name("settings.transportation.crew.update")
		route.Delete("/crew/{crew}", transportcrew.Destroy).Where("crew", routing.Number).Name("settings.transportation.crew.destroy")
	})
}

func registerBoatBoard(route *routing.Router) {
	route.Prefix("/boats").Middleware(guards.RequireFeature{Flag: features.Boats}).Group(func(route *routing.Router) {
		route.Get("", transportboards.Index(models.TransportBoat)).Middleware(can(models.PermReservationsView)).Name("boats.index")
		route.Post("/manifest", transportmanifests.Store(models.TransportBoat)).Middleware(can(models.PermReservationsView)).Name("boats.manifest")
		route.Middleware(can(models.PermReservationsManage)).Group(func(route *routing.Router) {
			route.Post("/sailings", boatsailings.Store).Name("boats.sailings.store")
			route.Put("/sailings", boatsailings.Update).Name("boats.sailings.update")
			route.Delete("/sailings/{run}", boatsailings.Destroy).Where("run", routing.Number).Name("boats.sailings.destroy")
			route.Post("/departures/{departure}/reset", boatresets.Store).Where("departure", routing.Number).Name("boats.departures.reset")
			route.Put("/departures/{departure}/cancellation", boatcancellations.Update).Where("departure", routing.Number).Name("boats.departures.cancellation")
			route.Post("/trips/move", boatmoves.Store).Name("boats.trips.move")
		})
	})
}

func registerTransferBoard(route *routing.Router) {
	route.Prefix("/transfers").Middleware(guards.RequireFeature{Flag: features.LandTransfers}).Group(func(route *routing.Router) {
		route.Get("", transportboards.Index(models.TransportRoad)).Middleware(can(models.PermReservationsView)).Name("transfers.index")
		route.Post("/manifest", transportmanifests.Store(models.TransportRoad)).Middleware(can(models.PermReservationsView)).Name("transfers.manifest")
		route.Put("/run", vanassignments.Update).Middleware(can(models.PermReservationsManage)).Name("transfers.run.update")
	})
}
