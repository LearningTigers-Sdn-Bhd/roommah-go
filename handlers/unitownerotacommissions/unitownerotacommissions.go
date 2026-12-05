package unitownerotacommissions

import (
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/actions/owners"
	"app/guards"
	"app/models"
)

type UpdateCommissionForm struct {
	Percent numeric.Decimal `json:"percent"`
}

func (f *UpdateCommissionForm) Rules() validation.Rules {
	return validation.For(f)
}

func Update(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	sourceID, err := r.PathInt("source")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[UpdateCommissionForm]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := owners.UpdateOTACommission(r, prop, models.CurrentUser(r), sourceID, form.Percent); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, owners.ErrOTACommissionNotOTA) || errors.Is(err, owners.ErrPercentOutOfRange) {
			return web.Invalid("percent", err.Error())
		}
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "OTA commission saved.")
	return web.Redirect("/p/" + prop.Code + "/settings/unit-owners/configuration")
}
