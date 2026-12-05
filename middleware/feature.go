package middleware

import (
	"net/http"

	"go.laravel.com/feature"
	"go.laravel.com/web"

	"app/models"
)

type RequireFeature struct {
	Flag *feature.Flag[*models.Property, bool]
}

func (m RequireFeature) Handle(r *web.Request, next web.Next) *web.Response {
	prop := CurrentProperty(r)
	if prop == nil || m.Flag == nil {
		return web.Abort(http.StatusNotFound)
	}
	active, err := feature.For(prop).Active(r, m.Flag)
	if err != nil {
		return web.Fail(err)
	}
	if !active {
		return web.Abort(http.StatusNotFound)
	}
	return next(r)
}
