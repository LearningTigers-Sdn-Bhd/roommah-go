package routes

import (
	"go.laravel.com/routing"

	"app/handlers/settings/apitokens"
	"app/models"
)

func registerAPITokenSettings(route *routing.Router) {
	route.Prefix("/settings/api-tokens").Middleware(can(models.PermSettingsManage)).Group(func(route *routing.Router) {
		route.Get("", apitokens.Index).Name("settings.api-tokens.index")
		route.Post("", apitokens.Store).Name("settings.api-tokens.store")
		route.Delete("/{token}", apitokens.Destroy).Where("token", routing.Number).Name("settings.api-tokens.destroy")
	})
}
