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
	appmiddleware "app/middleware"
	"app/models"
)

func registerIntegrationRoutes(route *routing.Router) {
	registerChannelManagerRoutes(route)
}

func registerChannelManagerRoutes(route *routing.Router) {
	route.Middleware(appmiddleware.RequireFeature{Flag: features.ChannelManager}).Group(func(route *routing.Router) {
		route.Middleware(can(models.PermChannelsView)).Group(func(route *routing.Router) {
			route.Get("/settings/channels", channels.Index).Name("settings.channels.index")
			route.Get("/settings/channels/certification", channelcertifications.Index).Name("settings.channels.certification")
		})
		route.Middleware(can(models.PermChannelsManage)).Group(func(route *routing.Router) {
			route.Post("/settings/channels/structure-sync", channelstructuresyncs.Store).Name("settings.channels.structure-sync")
			route.Post("/settings/channels/full-sync", channelfullsyncs.Store).Name("settings.channels.full-sync")
			route.Post("/settings/channels/connections", channelconnections.Store).Name("settings.channels.connections.store")
			route.Put("/settings/channels/connections/{connection}/mappings", channelmappings.Update).Name("settings.channels.mappings.update")
			route.Post("/settings/channels/connections/{connection}/activation", channelactivations.Store).Name("settings.channels.activation.store")
			route.Delete("/settings/channels/connections/{connection}/activation", channelactivations.Destroy).Name("settings.channels.activation.destroy")
			route.Post("/settings/channels/revisions/{revision}/retry", channelrevisionretries.Store).Name("settings.channels.revisions.retry")
			route.Post("/settings/channels/alerts/{alert}/resolve", channelalertresolutions.Store).Name("settings.channels.alerts.resolve")
		})
	})
}
