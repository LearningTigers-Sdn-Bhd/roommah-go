package admincommissionperiods

import (
	"app/handlers/admin/adminproperties"
	"errors"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/commissions"
	"app/models"
)

type startForm struct {
	Service  models.CommissionService `json:"service"`
	StartsOn string                   `json:"starts_on"`
}

func (f *startForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Service, rule.Required), rule.Field(&f.StartsOn, rule.Required))
}

type stopForm struct {
	EndsOn string `json:"ends_on"`
}

func (f *stopForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.EndsOn, rule.Required))
}

func property(r *web.Request) (models.Property, error) {
	return model.Query[models.Property]().WhereEq("code", strings.ToUpper(r.PathValue("code"))).First(r)
}

func Index(r *web.Request) *web.Response {
	p, err := property(r)
	if err != nil {
		return web.Fail(err)
	}
	periods, err := model.Query[models.PropertyCommissionPeriod]().WhereEq("property_id", p.ID).OrderByDesc("starts_on").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	shell, err := adminproperties.BuildShell(r, &p)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Commissions/Periods", inertia.Props{"shell": shell, "property": p.Name, "periods": periods, "action": action(p), "today": date.TodayIn(r, time.FixedZone("Malaysia", 8*60*60))})
}

func Store(r *web.Request) *web.Response {
	p, err := property(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[startForm]()
	if err != nil {
		return web.Fail(err)
	}
	start, err := date.Parse(form.StartsOn)
	if err != nil {
		return web.Invalid("starts_on", "Enter a start date.")
	}
	return result(p, "starts_on", commissions.StartPeriod(r, p.ID, models.CurrentUser(r), form.Service, start))
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[stopForm]()
	if err != nil {
		return web.Fail(err)
	}
	end, err := date.Parse(form.EndsOn)
	if err != nil {
		return web.Invalid("ends_on", "Enter an end date.")
	}
	return endPeriod(r, &end)
}

func Destroy(r *web.Request) *web.Response {
	return endPeriod(r, nil)
}

func endPeriod(r *web.Request, end *date.Date) *web.Response {
	p, err := property(r)
	if err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("period")
	if err != nil {
		return web.Fail(err)
	}
	return result(p, "ends_on", commissions.EndPeriod(r, p.ID, id, models.CurrentUser(r), end))
}

func result(p models.Property, field string, err error) *web.Response {
	if errors.Is(err, commissions.ErrInvalidPeriod) || errors.Is(err, commissions.ErrClosedPeriod) {
		return web.Invalid(field, err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect(action(p))
}

func action(p models.Property) string {
	return "/admin/properties/" + p.Code + "/commissions"
}
