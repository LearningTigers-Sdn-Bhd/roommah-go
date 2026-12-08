package portalbookings

import (
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/inventory"
	"app/actions/ledger"
	"app/actions/portal"
	"app/guards"
	"app/models"
)

type pageQuery struct {
	Page int `json:"page"`
}

type planChoice struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func Index(r *web.Request) *web.Response {
	scope := guards.CurrentPortal(r)
	query, err := r.Query[pageQuery]()
	if err != nil || query.Page < 0 || query.Page > 100000 {
		return web.Abort(http.StatusBadRequest)
	}
	page := max(1, query.Page)
	rows, err := portal.BookingRows(r, models.CurrentUser(r).ID, scope.Property.ID, false, (page-1)*50, 51)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Portal/Bookings", inertia.Props{
		"bookings": rows[:min(50, len(rows))], "next": len(rows) > 50, "page": page,
		"canBook": scope.Company.Status == models.CompanyActive,
	})
}

func Create(r *web.Request) *web.Response {
	scope := guards.CurrentPortal(r)
	if scope.Company.Status != models.CompanyActive {
		return web.Abort(http.StatusForbidden)
	}
	plans, err := inventory.CompanyBookingRatePlans(r, scope.Property.ID, &scope.Company.ID, inventory.CompanyRatePortal)
	if err != nil {
		return web.Fail(err)
	}
	choices := make([]planChoice, 0, len(plans))
	for _, plan := range plans {
		choices = append(choices, planChoice{plan.ID, plan.Name})
	}
	return inertia.Render("Portal/Book", inertia.Props{"plans": choices, "today": scope.Property.BusinessDate, "identityTypes": models.IdentityDocumentOptions()})
}

func Store(r *web.Request) *web.Response {
	input, err := r.Bind[portal.BookingInput]()
	if err != nil {
		return web.Fail(err)
	}
	scope := guards.CurrentPortal(r)
	group, err := portal.CreateBooking(r, &scope.Property, models.CurrentUser(r), scope.Company.ID, input)
	switch {
	case errors.Is(err, portal.ErrPriceChanged):
		return web.Invalid("expected_total", err.Error())
	case errors.Is(err, portal.ErrBookingLines), errors.Is(err, portal.ErrPlanUnavailable),
		errors.Is(err, portal.ErrCompanySuspended), errors.Is(err, inventory.ErrOnlineStayDates),
		errors.Is(err, inventory.ErrOnlineStayParty), errors.Is(err, inventory.ErrNoAvailability),
		errors.Is(err, inventory.ErrRestrictionBlocked), errors.Is(err, inventory.ErrRatePlanMismatch),
		errors.Is(err, inventory.ErrAdultsExceedUnitMax), errors.Is(err, inventory.ErrChildAgesInvalid),
		errors.Is(err, ledger.ErrCreditLimitExceeded), errors.Is(err, portal.ErrGuestDetails),
		errors.Is(err, portal.ErrBookingReference), errors.Is(err, ledger.ErrGuestGenderInvalid),
		errors.Is(err, ledger.ErrIDDocTypeInvalid), errors.Is(err, ledger.ErrIDDocNumberInvalid):
		return web.Invalid("booking", err.Error())
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case err != nil:
		return web.Fail(err)
	}
	return web.Redirect(portal.BookingPath(scope.Property.Code, group.ID))
}
