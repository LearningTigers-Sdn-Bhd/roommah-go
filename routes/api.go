package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/guards"
	"app/handlers/channels/channexwebhooks"
	"app/handlers/folio/curlecwebhooks"
	"app/handlers/operations/aiapimessages"
	"app/handlers/operations/resendwebhooks"
	"app/models"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	registerBookingAPI(route)
	registerConciergePaymentReturn(route)
	registerConciergeCheckoutAPI(route)
	registerKeyportAPI(route)
	registerKioskAPI(route)
	route.Post("/ai/v1/messages", aiapimessages.Store).Limits(web.Limits{Body: 24 << 10}).
		Name("ai-api.messages.store").Middleware(guards.RequireAPIToken{Ability: models.APIAbilityAIChat})
	route.Post("/webhooks/curlec/test", curlecwebhooks.Store).Name("webhooks.curlec.test").
		Middleware(middleware.ThrottlePerMinute(120).WithBucket("curlec-test"))
	route.Post("/webhooks/curlec", curlecwebhooks.StoreLive).Name("webhooks.curlec.live").
		Middleware(middleware.ThrottlePerMinute(120).WithBucket("curlec-live"))
	route.Post("/webhooks/channex", channexwebhooks.Store).Name("webhooks.channex")
	route.Post("/webhooks/resend", resendwebhooks.Store).Name("webhooks.resend")
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
