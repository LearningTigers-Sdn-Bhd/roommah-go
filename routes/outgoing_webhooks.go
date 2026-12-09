package routes

import (
	"go.laravel.com/routing"

	"app/handlers/settings/webhookdeliveries"
	"app/handlers/settings/webhookendpoints"
	"app/handlers/settings/webhookretries"
	"app/handlers/settings/webhooksecrets"
	"app/handlers/settings/webhooktests"
)

func registerWebhookRoutes(route *routing.Router) {
	route.Prefix("/settings/webhooks").Middleware(requirePropertyOwner{}).Group(func(route *routing.Router) {
		route.Get("", webhookendpoints.Index).Name("settings.webhooks.index")
		route.Get("/create", webhookendpoints.Create).Name("settings.webhooks.create")
		route.Get("/endpoints/{endpoint}/edit", webhookendpoints.Edit).Where("endpoint", routing.Number).Name("settings.webhooks.edit")
		route.Post("", webhookendpoints.Store).Name("settings.webhooks.store")
		route.Put("/endpoints/{endpoint}", webhookendpoints.Update).Where("endpoint", routing.Number).Name("settings.webhooks.update")
		route.Post("/endpoints/{endpoint}/secret", webhooksecrets.Store).Where("endpoint", routing.Number).Name("settings.webhooks.secrets.store")
		route.Post("/endpoints/{endpoint}/tests", webhooktests.Store).Where("endpoint", routing.Number).Name("settings.webhooks.tests.store")
		route.Get("/deliveries", webhookdeliveries.Index).Name("settings.webhooks.deliveries.index")
		route.Get("/deliveries/{delivery}", webhookdeliveries.Show).Where("delivery", routing.Number).Name("settings.webhooks.deliveries.show")
		route.Post("/deliveries/{delivery}/retries", webhookretries.Store).Where("delivery", routing.Number).Name("settings.webhooks.retries.store")
	})
}
