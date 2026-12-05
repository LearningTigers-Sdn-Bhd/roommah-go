package adminbookingmode

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/booking"
	"app/models"
)

type ModeForm struct {
	Mode models.BookingWebsiteMode `json:"mode"`
}

func (f *ModeForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Mode, rule.Required, rule.In(string(models.BookingMicrosite), string(models.BookingAPIOnly))))
}

func Update(r *web.Request) *web.Response {
	prop, err := model.Query[models.Property]().WhereEq("code", strings.ToUpper(r.PathValue("code"))).First(r)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[ModeForm]()
	if err != nil {
		return web.Fail(err)
	}
	err = booking.SwitchBookingWebsiteMode(r, &prop, models.CurrentUser(r), form.Mode)
	if errors.Is(err, booking.ErrBookingOffline) {
		return web.Invalid("mode", "Enable the Booking website feature before changing its mode.")
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Booking website mode updated.")
	return web.Back()
}
