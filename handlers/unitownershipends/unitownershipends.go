package unitownershipends

import (
	"errors"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

type EndPeriodForm struct {
	EndsOn string `json:"ends_on"`
}

func (f *EndPeriodForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.EndsOn, rule.Required),
	)
}

func Store(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	periodID, err := r.PathInt("period")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[EndPeriodForm]()
	if err != nil {
		return web.Fail(err)
	}
	endsOn, err := date.Parse(form.EndsOn)
	if err != nil {
		return web.Invalid("ends_on", "Use YYYY-MM-DD date format.")
	}
	if _, err := actions.EndUnitOwnershipPeriod(r, prop, models.CurrentUser(r), periodID, endsOn); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, actions.ErrOwnershipDatesInvalid) || errors.Is(err, actions.ErrOwnershipAlreadyEnded) {
			return web.Invalid("ends_on", err.Error())
		}
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Ownership period ended.")
	return web.Redirect("/p/" + prop.Code + "/settings/unit-owners")
}
