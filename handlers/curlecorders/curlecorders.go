package curlecorders

import (
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

// Store creates a Curlec sandbox order. The server always computes the amount; any browser amount is ignored.
func Store(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}

	order, err := actions.CreateCurlecTestOrder(r, prop, models.CurrentUser(r), stayID)
	if err != nil {
		switch {
		case db.IsNotFound(err):
			return web.Abort(http.StatusNotFound)
		case errors.Is(err, actions.ErrCurlecNotConfigured),
			errors.Is(err, actions.ErrCurlecNothingDue),
			errors.Is(err, actions.ErrStayNotPostable):
			return web.JSON(map[string]string{"error": err.Error()}).WithStatus(http.StatusUnprocessableEntity)
		default:
			return web.Fail(err)
		}
	}

	return web.JSON(order).WithStatus(http.StatusCreated)
}
