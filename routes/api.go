package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/channexwebhooks"
	"app/handlers/curlecwebhooks"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Post("/webhooks/curlec/test", curlecwebhooks.Store).Name("webhooks.curlec.test")
	route.Post("/webhooks/channex", channexwebhooks.Store).Name("webhooks.channex")
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
