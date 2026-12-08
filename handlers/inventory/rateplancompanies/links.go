package rateplancompanies

import (
	"net/http"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/inventory"
	"app/guards"
	"app/models"
)

type addForm struct {
	CompanyIDs []int64 `json:"company_ids"`
}

func (f *addForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.CompanyIDs, rule.Required, rule.Min(1), rule.Each(rule.Min(1))))
}

type channelsForm struct {
	AtDesk   *bool `json:"at_desk"`
	InPortal *bool `json:"in_portal"`
}

func (f *channelsForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.AtDesk, rule.Required), rule.Field(&f.InPortal, rule.Required))
}

func Store(r *web.Request) *web.Response {
	planID, err := r.PathInt("plan")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[addForm]()
	if err != nil {
		return web.Fail(err)
	}
	err = inventory.AddRatePlanCompanies(r, guards.CurrentProperty(r).ID, models.CurrentUser(r), planID, form.CompanyIDs)
	return respond(r, planID, err)
}

func UpdateLink(r *web.Request) *web.Response {
	planID, companyID, ok := linkIDs(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[channelsForm]()
	if err != nil {
		return web.Fail(err)
	}
	err = inventory.UpdateRatePlanCompany(r, guards.CurrentProperty(r).ID, models.CurrentUser(r), planID, companyID, *form.AtDesk, *form.InPortal)
	return respond(r, planID, err)
}

func Destroy(r *web.Request) *web.Response {
	planID, companyID, ok := linkIDs(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	err := inventory.RemoveRatePlanCompany(r, guards.CurrentProperty(r).ID, models.CurrentUser(r), planID, companyID)
	return respond(r, planID, err)
}

func linkIDs(r *web.Request) (int64, int64, bool) {
	planID, planErr := r.PathInt("plan")
	companyID, companyErr := r.PathInt("company")
	return planID, companyID, planErr == nil && companyErr == nil
}
