package routes

import (
	"go.laravel.com/routing"

	"app/features"
	"app/handlers/channelactivations"
	"app/handlers/channelalertresolutions"
	"app/handlers/channelcertifications"
	"app/handlers/channelconnections"
	"app/handlers/channelfullsyncs"
	"app/handlers/channelmappings"
	"app/handlers/channelrevisionretries"
	"app/handlers/channels"
	"app/handlers/channelstructuresyncs"
	"app/handlers/conciergesettings"
	"app/handlers/conciergewifi"
	"app/handlers/doorlockconnections"
	"app/handlers/doorlocks"
	"app/handlers/doorlocksyncs"
	"app/handlers/doorlockunits"
	"app/handlers/doorlockunlocks"
	"app/handlers/doorpasscoderetries"
	"app/handlers/doorpasscodereveals"
	"app/handlers/doorpasscoderevokes"
	"app/handlers/doorpasscodes"
	"app/handlers/stayconciergelinks"
	"app/handlers/staypasscodesyncs"
	appmiddleware "app/middleware"
	"app/models"
)

func registerIntegrationRoutes(route *routing.Router) {
	registerChannelManagerRoutes(route)
	registerDoorLockRoutes(route)
	registerConciergeRoutes(route)
}

func registerChannelManagerRoutes(route *routing.Router) {
	route.Middleware(appmiddleware.RequireFeature{Flag: features.ChannelManager}).Group(func(route *routing.Router) {
		route.Middleware(can(models.PermChannelsView)).Group(func(route *routing.Router) {
			route.Get("/settings/channels", channels.Index).Name("settings.channels.index")
			route.Get("/settings/channels/certification", channelcertifications.Index).Name("settings.channels.certification")
		})
		route.Middleware(can(models.PermChannelsManage)).Group(func(route *routing.Router) {
			route.Middleware(appmiddleware.EnsurePropertyIsLive{}).Post("/settings/channels/structure-sync", channelstructuresyncs.Store).Name("settings.channels.structure-sync")
			route.Middleware(appmiddleware.EnsurePropertyIsLive{}).Post("/settings/channels/full-sync", channelfullsyncs.Store).Name("settings.channels.full-sync")
			route.Middleware(appmiddleware.EnsurePropertyIsLive{}).Post("/settings/channels/connections", channelconnections.Store).Name("settings.channels.connections.store")
			route.Middleware(appmiddleware.EnsurePropertyIsLive{}).Put("/settings/channels/connections/{connection}/mappings", channelmappings.Update).Name("settings.channels.mappings.update")
			route.Middleware(appmiddleware.EnsurePropertyIsLive{}).Post("/settings/channels/connections/{connection}/activation", channelactivations.Store).Name("settings.channels.activation.store")
			route.Delete("/settings/channels/connections/{connection}/activation", channelactivations.Destroy).Name("settings.channels.activation.destroy")
			route.Middleware(appmiddleware.EnsurePropertyIsLive{}).Post("/settings/channels/revisions/{revision}/retry", channelrevisionretries.Store).Name("settings.channels.revisions.retry")
			route.Post("/settings/channels/alerts/{alert}/resolve", channelalertresolutions.Store).Name("settings.channels.alerts.resolve")
		})
	})
}

func registerDoorLockRoutes(route *routing.Router) {
	route.Middleware(appmiddleware.RequireFeature{Flag: features.DoorLocks}).Group(func(route *routing.Router) {
		route.Middleware(can(models.PermLocksView)).Group(func(route *routing.Router) {
			route.Get("/settings/door-locks", doorlocks.Index).Name("settings.door-locks.index")
			route.Middleware(appmiddleware.EnsurePropertyIsLive{}).Post("/stays/{stay}/passcodes/{passcode}/reveal", doorpasscodereveals.Store).Name("stays.passcodes.reveal")
		})
		route.Middleware(can(models.PermLocksManage)).Group(func(route *routing.Router) {
			route.Put("/settings/door-locks/connection", doorlockconnections.Update).Name("settings.door-locks.connection.update")
			route.Post("/settings/door-locks/sync", doorlocksyncs.Store).Name("settings.door-locks.sync")
			route.Put("/settings/door-locks/locks/{lock}/unit", doorlockunits.Update).Name("settings.door-locks.locks.unit")
			route.Middleware(appmiddleware.EnsurePropertyIsLive{}).Post("/settings/door-locks/locks/{lock}/unlock", doorlockunlocks.Store).Name("settings.door-locks.locks.unlock")
			route.Middleware(appmiddleware.EnsurePropertyIsLive{}).Post("/settings/door-locks/passcodes", doorpasscodes.Store).Name("settings.door-locks.passcodes.store")
			route.Post("/settings/door-locks/passcodes/{passcode}/revoke", doorpasscoderevokes.Store).Name("settings.door-locks.passcodes.revoke")
			route.Middleware(appmiddleware.EnsurePropertyIsLive{}).Post("/settings/door-locks/passcodes/{passcode}/retry", doorpasscoderetries.Store).Name("settings.door-locks.passcodes.retry")
			route.Middleware(appmiddleware.EnsurePropertyIsLive{}).Post("/stays/{stay}/passcodes/sync", staypasscodesyncs.Store).Name("stays.passcodes.sync")
		})
	})
}

func registerConciergeRoutes(route *routing.Router) {
	route.Middleware(can(models.PermConciergeManage)).Group(func(route *routing.Router) {
		route.Get("/settings/concierge", conciergesettings.Edit).Name("settings.concierge.edit")
		route.Put("/settings/concierge", conciergesettings.Update).Name("settings.concierge.update")
		route.Post("/settings/concierge/wifi", conciergewifi.Store).Name("settings.concierge.wifi.store")
		route.Put("/settings/concierge/wifi/{network}", conciergewifi.Update).Name("settings.concierge.wifi.update")
		route.Delete("/settings/concierge/wifi/{network}", conciergewifi.Destroy).Name("settings.concierge.wifi.destroy")
	})
	route.Middleware(can(models.PermReservationsManage), appmiddleware.EnsurePropertyIsLive{}).
		Post("/stays/{stay}/concierge-link", stayconciergelinks.Store).Name("stays.concierge-link.store")
}
