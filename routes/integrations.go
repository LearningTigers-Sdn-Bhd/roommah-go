package routes

import (
	"go.laravel.com/routing"

	"app/features"
	"app/guards"
	"app/handlers/channels/channelactivations"
	"app/handlers/channels/channelalertresolutions"
	"app/handlers/channels/channelcertifications"
	"app/handlers/channels/channelconnections"
	"app/handlers/channels/channelfullsyncs"
	"app/handlers/channels/channelmappings"
	"app/handlers/channels/channelrevisionretries"
	"app/handlers/channels/channels"
	"app/handlers/channels/channelstructuresyncs"
	"app/handlers/doorlocks/doorlockconnections"
	"app/handlers/doorlocks/doorlocks"
	"app/handlers/doorlocks/doorlocksyncs"
	"app/handlers/doorlocks/doorlockunits"
	"app/handlers/doorlocks/doorlockunlocks"
	"app/handlers/doorlocks/doorpasscoderetries"
	"app/handlers/doorlocks/doorpasscodereveals"
	"app/handlers/doorlocks/doorpasscoderevokes"
	"app/handlers/doorlocks/doorpasscodes"
	"app/handlers/doorlocks/elocklocks"
	"app/handlers/doorlocks/keyportdevicerevokes"
	"app/handlers/doorlocks/keyportdevices"
	"app/handlers/doorlocks/keyportjobcancels"
	"app/handlers/doorlocks/keyportpairingcodes"
	"app/handlers/doorlocks/staykeycards"
	"app/handlers/doorlocks/staypasscodesyncs"
	"app/handlers/settings/conciergesettings"
	"app/handlers/settings/conciergewifi"
	"app/handlers/stays/stayconciergelinks"
	"app/models"
)

func registerIntegrationRoutes(route *routing.Router) {
	registerChannelManagerRoutes(route)
	registerDoorLockRoutes(route)
	registerConciergeRoutes(route)
	registerWebhookRoutes(route)
}

func registerChannelManagerRoutes(route *routing.Router) {
	route.Middleware(guards.RequireFeature{Flag: features.ChannelManager}).Group(func(route *routing.Router) {
		route.Middleware(can(models.PermChannelsView)).Group(func(route *routing.Router) {
			route.Get("/settings/channels", channels.Index).Name("settings.channels.index")
			route.Get("/settings/channels/certification", channelcertifications.Index).Name("settings.channels.certification")
		})
		route.Middleware(can(models.PermChannelsManage)).Group(func(route *routing.Router) {
			registerChannelWrites(route, "/settings/channels", "settings.channels")
		})
	})
}

func registerAdminChannelRoutes(route *routing.Router) {
	route.Middleware(guards.ScopeAdminProperty{}, guards.RequireFeature{Flag: features.ChannelManager}).
		Prefix("/properties/{code}/channels").Group(func(route *routing.Router) {
		route.Get("", channels.Index).Name("admin.properties.channels.index")
		route.Middleware(guards.RequireSupportTwoFactor{}).Group(func(route *routing.Router) {
			registerChannelWrites(route, "", "admin.properties.channels")
		})
	})
}

func registerChannelWrites(route *routing.Router, path, name string) {
	route.Middleware(guards.EnsurePropertyIsLive{}).Post(path+"/structure-sync", channelstructuresyncs.Store).Name(name + ".structure-sync")
	route.Middleware(guards.EnsurePropertyIsLive{}).Post(path+"/full-sync", channelfullsyncs.Store).Name(name + ".full-sync")
	route.Middleware(guards.EnsurePropertyIsLive{}).Post(path+"/connections", channelconnections.Store).Name(name + ".connections.store")
	route.Middleware(guards.EnsurePropertyIsLive{}).Put(path+"/connections/{connection}/mappings", channelmappings.Update).Name(name + ".mappings.update")
	route.Middleware(guards.EnsurePropertyIsLive{}).Post(path+"/connections/{connection}/activation", channelactivations.Store).Name(name + ".activation.store")
	route.Delete(path+"/connections/{connection}/activation", channelactivations.Destroy).Name(name + ".activation.destroy")
	route.Middleware(guards.EnsurePropertyIsLive{}).Post(path+"/revisions/{revision}/retry", channelrevisionretries.Store).Name(name + ".revisions.retry")
	route.Post(path+"/alerts/{alert}/resolve", channelalertresolutions.Store).Name(name + ".alerts.resolve")
}

func registerDoorLockRoutes(route *routing.Router) {
	route.Middleware(guards.RequireFeature{Flag: features.DoorLocks}).Group(func(route *routing.Router) {
		route.Middleware(can(models.PermLocksView)).Group(func(route *routing.Router) {
			route.Get("/settings/door-locks", doorlocks.Index).Name("settings.door-locks.index")
		})
		route.Middleware(guards.RequireDoorLockProvider{Provider: models.LockProviderTTLock}).Group(func(route *routing.Router) {
			route.Middleware(can(models.PermLocksView), guards.EnsurePropertyIsLive{}).
				Post("/stays/{stay}/passcodes/{passcode}/reveal", doorpasscodereveals.Store).Name("stays.passcodes.reveal")
			route.Middleware(can(models.PermLocksManage)).Group(func(route *routing.Router) {
				route.Put("/settings/door-locks/connection", doorlockconnections.Update).Name("settings.door-locks.connection.update")
				route.Post("/settings/door-locks/sync", doorlocksyncs.Store).Name("settings.door-locks.sync")
				route.Put("/settings/door-locks/locks/{lock}/unit", doorlockunits.Update).Name("settings.door-locks.locks.unit")
				route.Middleware(guards.EnsurePropertyIsLive{}).Post("/settings/door-locks/locks/{lock}/unlock", doorlockunlocks.Store).Name("settings.door-locks.locks.unlock")
				route.Middleware(guards.EnsurePropertyIsLive{}).Post("/settings/door-locks/passcodes", doorpasscodes.Store).Name("settings.door-locks.passcodes.store")
				route.Post("/settings/door-locks/passcodes/{passcode}/revoke", doorpasscoderevokes.Store).Name("settings.door-locks.passcodes.revoke")
				route.Middleware(guards.EnsurePropertyIsLive{}).Post("/settings/door-locks/passcodes/{passcode}/retry", doorpasscoderetries.Store).Name("settings.door-locks.passcodes.retry")
				route.Middleware(guards.EnsurePropertyIsLive{}).Post("/stays/{stay}/passcodes/sync", staypasscodesyncs.Store).Name("stays.passcodes.sync")
			})
		})
		route.Middleware(guards.RequireDoorLockProvider{Provider: models.LockProviderELock}).Group(func(route *routing.Router) {
			route.Middleware(can(models.PermLocksManage)).Group(func(route *routing.Router) {
				route.Post("/settings/door-locks/elocks", elocklocks.Store).Name("settings.door-locks.elocks.store")
				route.Put("/settings/door-locks/elocks/{lock}", elocklocks.Update).Name("settings.door-locks.elocks.update")
				route.Delete("/settings/door-locks/elocks/{lock}", elocklocks.Destroy).Name("settings.door-locks.elocks.destroy")
				route.Post("/settings/door-locks/keyport/pairing-codes", keyportpairingcodes.Store).Name("settings.keyport.codes.store")
				route.Post("/settings/door-locks/keyport/devices/{device}/revoke", keyportdevicerevokes.Store).Name("settings.keyport.devices.revoke")
				route.Delete("/settings/door-locks/keyport/devices/{device}", keyportdevices.Destroy).Name("settings.keyport.devices.destroy")
				route.Post("/settings/door-locks/keyport/jobs/{job}/cancel", keyportjobcancels.Store).Name("settings.keyport.jobs.cancel")
			})
			route.Middleware(can(models.PermReservationsManage), guards.EnsurePropertyIsLive{}).Group(func(route *routing.Router) {
				route.Post("/stays/{stay}/key-cards", staykeycards.Store).Name("stays.key-cards.store")
				route.Post("/stays/{stay}/key-cards/{job}/cancel", keyportjobcancels.Store).Name("stays.key-cards.cancel")
			})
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
	route.Middleware(can(models.PermReservationsManage), guards.EnsurePropertyIsLive{}).
		Post("/stays/{stay}/concierge-link", stayconciergelinks.Store).Name("stays.concierge-link.store")
}
