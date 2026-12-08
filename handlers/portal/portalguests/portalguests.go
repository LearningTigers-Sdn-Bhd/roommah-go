package portalguests

import (
	"errors"
	"net/http"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/actions/portal"
	"app/guards"
	"app/models"
)

type guestForm struct {
	portal.GuestInput
	StayID int64 `json:"stay_id"`
}

func (f *guestForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(200)),
		rule.Field(&f.Email, rule.Email, rule.Max(255)),
		rule.Field(&f.Phone, rule.Max(40)),
		rule.Field(&f.Nationality, rule.Max(2)),
		rule.Field(&f.Address, rule.Max(200)),
		rule.Field(&f.City, rule.Max(100)),
		rule.Field(&f.Country, rule.Max(2)),
		rule.Field(&f.DocumentNumber, rule.Max(80)),
	)
}

func Store(r *web.Request) *web.Response { return save(r, 0) }

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("guest")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	return save(r, id)
}

func save(r *web.Request, guestID int64) *web.Response {
	groupID, err := r.PathInt("group")
	if err != nil || groupID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[guestForm]()
	if err != nil {
		return web.Fail(err)
	}
	scope := guards.CurrentPortal(r)
	err = portal.SaveBookingGuest(r, &scope.Property, models.CurrentUser(r), scope.Company.ID, groupID, form.StayID, guestID, form.GuestInput)
	switch {
	case errors.Is(err, portal.ErrCompanySuspended), errors.Is(err, portal.ErrGuestEditClosed),
		errors.Is(err, portal.ErrGuestCapacity), errors.Is(err, portal.ErrGuestShared), errors.Is(err, ledger.ErrGuestGenderInvalid),
		errors.Is(err, ledger.ErrIDDocTypeInvalid), errors.Is(err, ledger.ErrIDDocNumberInvalid):
		return web.Invalid("guest", err.Error())
	case err != nil:
		return web.Fail(err)
	}
	return web.Redirect(portal.BookingPath(scope.Property.Code, groupID) + "/guests")
}
