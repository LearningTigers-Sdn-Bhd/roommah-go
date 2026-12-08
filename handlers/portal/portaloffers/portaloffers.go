package portaloffers

import (
	"errors"
	"net/http"

	"go.laravel.com/web"

	"app/actions/inventory"
	"app/actions/portal"
	"app/guards"
)

func Store(r *web.Request) *web.Response {
	input, err := r.Bind[portal.OfferInput]()
	if err != nil {
		return web.Fail(err)
	}
	scope := guards.CurrentPortal(r)
	offers, err := portal.Offers(r, &scope.Property, scope.Company, input)
	switch {
	case errors.Is(err, portal.ErrBookingLines), errors.Is(err, portal.ErrPlanUnavailable),
		errors.Is(err, portal.ErrCompanySuspended), errors.Is(err, inventory.ErrOnlineStayDates),
		errors.Is(err, inventory.ErrOnlineStayParty), errors.Is(err, inventory.ErrChildAgesInvalid):
		return web.JSON(map[string]string{"message": err.Error()}).WithStatus(http.StatusUnprocessableEntity)
	case err != nil:
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"offers": offers})
}
