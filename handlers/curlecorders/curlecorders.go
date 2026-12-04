package curlecorders

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

// Store creates a real Curlec order via the gateway. The server always computes the amount; any browser amount is ignored.
func Store(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}

	isInertia := r.Request.Header.Get("X-Inertia") != ""
	order, err := actions.CreateCurlecTestOrder(r, prop, models.CurrentUser(r), stayID)
	if err != nil {
		return mapOrderError(err, isInertia)
	}

	if isInertia {
		inertia.Flash(r, "toast", fmt.Sprintf("Curlec order %s created for %s %s.", order.OrderID, order.Currency, order.Amount))
		return web.Redirect(fmt.Sprintf("/p/%s/stays/%d/folio", prop.Code, stayID))
	}
	return web.JSON(order).WithStatus(http.StatusCreated)
}

func mapOrderError(err error, isInertia bool) *web.Response {
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, actions.ErrCurlecNotConfigured),
		errors.Is(err, actions.ErrCurlecNothingDue),
		errors.Is(err, actions.ErrStayNotPostable),
		errors.Is(err, actions.ErrBusinessDateClosed),
		errors.Is(err, actions.ErrBusinessDateAuditing):
		if isInertia {
			return web.Invalid("curlec", err.Error())
		}
		return web.JSON(map[string]string{"error": err.Error()}).WithStatus(http.StatusUnprocessableEntity)
	default:
		return web.Fail(err)
	}
}
