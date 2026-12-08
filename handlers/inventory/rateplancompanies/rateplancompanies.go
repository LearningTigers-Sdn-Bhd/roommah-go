package rateplancompanies

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/inventory"
	"app/guards"
	"app/models"
)

type settingsForm struct {
	Access   models.RatePlanCompanyAccess                `json:"company_access"`
	Market   validation.Sometimes[*models.CompanyMarket] `json:"company_market"`
	AtDesk   *bool                                       `json:"company_at_desk"`
	InPortal *bool                                       `json:"company_in_portal"`
}

func (f *settingsForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Access, rule.Required, rule.In("everyone", "all", "selected")))
}

type companyOption struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	AtDesk   bool   `json:"atDesk"`
	InPortal bool   `json:"inPortal"`
	Linked   bool   `json:"linked"`
}

func Edit(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	id, err := r.PathInt("plan")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	plan, err := model.Query[models.RatePlan]().WhereEq("property_id", prop.ID).WhereEq("id", id).First(r)
	if err != nil {
		return respond(r, id, err)
	}
	manageLinks := !plan.IsArchived() && guards.HasPermission(r, models.PermCompanyManage)
	companies := []companyOption{}
	if plan.CompanyAccess == models.RatePlanSelectedCompanies {
		companies, err = planCompanies(r, prop.ID, id, manageLinks)
		if err != nil {
			return web.Fail(err)
		}
	}
	markets := append([]models.EnumOption{{Value: "", Label: "Local and international"}}, models.CompanyMarketOptions()...)
	return inertia.Render("Rates/Companies", inertia.Props{
		"planName": plan.Name, "archived": plan.IsArchived(), "canManageLinks": manageLinks,
		"companyAccess": plan.CompanyAccess, "companyMarket": plan.CompanyMarket,
		"companyAtDesk": plan.CompanyAtDesk, "companyInPortal": plan.CompanyInPortal,
		"accessOptions": models.RatePlanCompanyAccessOptions(), "marketOptions": markets, "companies": companies,
		"listUrl": listURL(prop.Code), "url": companiesURL(prop.Code, id),
		"companyRatesBaseUrl": companyRatesBaseURL(r, prop.Code),
	})
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("plan")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[settingsForm]()
	if err != nil {
		return web.Fail(err)
	}
	market, supplied := form.Market.Get()
	err = inventory.SetRatePlanCompanyAccess(r, guards.CurrentProperty(r).ID, models.CurrentUser(r), id, inventory.RatePlanCompanySettings{
		Access: form.Access, Market: market, SetMarket: supplied,
		AtDesk: form.AtDesk == nil || *form.AtDesk, InPortal: form.InPortal == nil || *form.InPortal,
	})
	return respond(r, id, err)
}

func planCompanies(r *web.Request, propertyID, planID int64, includeCandidates bool) ([]companyOption, error) {
	return db.Select[companyOption](r, `
		select c.id, c.name, coalesce(l.at_desk, false) as at_desk,
			coalesce(l.in_portal, false) as in_portal, l.id is not null as linked
		from companies c left join company_rate_plans l
			on l.property_id = c.property_id and l.company_id = c.id and l.rate_plan_id = ?
		where c.property_id = ? and (l.id is not null or (? and c.status = 'active'))
		order by lower(c.name), c.id
	`, planID, propertyID, includeCandidates)
}

func respond(r *web.Request, planID int64, err error) *web.Response {
	switch {
	case err == nil:
		inertia.Flash(r, "toast", "Company rate access saved.")
		return web.Redirect(companiesURL(guards.CurrentProperty(r).Code, planID))
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, inventory.ErrCompanyRateMarket):
		return web.Invalid("company_market", err.Error())
	case errors.Is(err, inventory.ErrCompanyRateChannel):
		return web.Invalid("company_at_desk", err.Error())
	case errors.Is(err, inventory.ErrCompanyLinkChannel):
		return web.Invalid("at_desk", err.Error())
	case errors.Is(err, inventory.ErrCompanyRateCompany):
		return web.Invalid("company_ids", err.Error())
	case errors.Is(err, inventory.ErrRatePlanArchived), errors.Is(err, inventory.ErrCompanyRateAccess), errors.Is(err, inventory.ErrCompanyRateMode):
		return web.Invalid("company_access", err.Error())
	default:
		return web.Fail(err)
	}
}

func listURL(code string) string {
	return "/p/" + code + "/rates/plans"
}

func companiesURL(code string, planID int64) string {
	return fmt.Sprintf("%s/%d/companies", listURL(code), planID)
}

func companyRatesBaseURL(r *web.Request, code string) string {
	if guards.HasPermission(r, models.PermCompanyView) {
		return "/p/" + code + "/finance/city-ledger/companies"
	}
	return ""
}
