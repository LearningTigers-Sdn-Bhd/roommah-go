package portalcancellations

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/portal"
	"app/guards"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("group")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	scope := guards.CurrentPortal(r)
	request := strings.HasSuffix(r.URL.Path, "/cancellation-requests")
	err = portal.CancelBooking(r, &scope.Property, models.CurrentUser(r), scope.Company.ID, id, request)
	switch {
	case errors.Is(err, portal.ErrBookingClosed), errors.Is(err, portal.ErrCutoffPassed),
		errors.Is(err, portal.ErrBeforeCutoff), errors.Is(err, portal.ErrCompanySuspended):
		return web.Invalid("cancellation", err.Error())
	case err != nil:
		return web.Fail(err)
	}
	message := "Booking cancelled."
	if request {
		message = "Cancellation requested."
	}
	inertia.Flash(r, "toast", message)
	return web.Redirect(portal.BookingPath(scope.Property.Code, id))
}
