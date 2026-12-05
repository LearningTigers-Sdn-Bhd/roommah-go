package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/channels/channexwebhooks"
	"app/handlers/folio/curlecwebhooks"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	registerBookingAPI(route)
	route.Post("/webhooks/curlec/test", curlecwebhooks.Store).Name("webhooks.curlec.test").
		Middleware(middleware.ThrottlePerMinute(120).WithBucket("curlec-test"))
	route.Post("/webhooks/curlec", curlecwebhooks.StoreLive).Name("webhooks.curlec.live").
		Middleware(middleware.ThrottlePerMinute(120).WithBucket("curlec-live"))
	route.Post("/webhooks/channex", channexwebhooks.Store).Name("webhooks.channex")
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
