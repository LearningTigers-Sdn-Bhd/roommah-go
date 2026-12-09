package guards

import (
	"net/http"

	"go.laravel.com/feature"
	"go.laravel.com/web"

	"app/features"
)

type RequireTransportation struct{}

func (RequireTransportation) Handle(r *web.Request, next web.Next) *web.Response {
	scope := feature.For(CurrentProperty(r))
	boats, err := scope.Active(r, features.Boats)
	if err != nil {
		return web.Fail(err)
	}
	if boats {
		return next(r)
	}
	road, err := scope.Active(r, features.LandTransfers)
	if err != nil {
		return web.Fail(err)
	}
	if !road {
		return web.Abort(http.StatusNotFound)
	}
	return next(r)
}
