package middleware

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

type EnsurePropertyIsLive struct{}

func (EnsurePropertyIsLive) Handle(r *web.Request, next web.Next) *web.Response {
	prop := CurrentProperty(r)
	if prop.Status == models.PropertyLive {
		return next(r)
	}

	const message = "This property is still in setup. Ask the property owner to finish setup and request go-live approval."
	if r.ExpectsJSON() {
		return web.JSON(map[string]string{"message": message}).WithStatus(http.StatusForbidden)
	}

	return inertia.Render("Error", inertia.Props{
		"error": map[string]any{"status": http.StatusForbidden, "message": message},
	}).WithStatus(http.StatusForbidden)
}
