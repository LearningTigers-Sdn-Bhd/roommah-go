package companyrates

import (
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/access"
	"app/actions/inventory"
	"app/guards"
	"app/handlers/cityledger/citycompanies"
	"app/models"
)

type row struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Pricing  string `json:"pricing"`
	AtDesk   bool   `json:"atDesk"`
	InPortal bool   `json:"inPortal"`
	URL      string `json:"url"`
}

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("company")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	prop := guards.CurrentProperty(r)
	company, err := access.FindCompany(r, prop.ID, id)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	rates, err := inventory.ConfiguredCompanyRatePlans(r, prop.ID, company.ID)
	if err != nil {
		return web.Fail(err)
	}
	rows := make([]row, 0, len(rates))
	canEditRates := guards.HasPermission(r, models.PermRatesManage)
	for _, rate := range rates {
		item := row{ID: rate.ID, Name: rate.Name, Pricing: rate.PricingBasis.Label(), AtDesk: rate.AtDesk, InPortal: rate.InPortal}
		if canEditRates {
			item.URL = fmt.Sprintf("/p/%s/rates/plans/%d/companies", prop.Code, rate.ID)
		}
		rows = append(rows, item)
	}
	detail := citycompanies.BuildDetail(prop.Code, company)
	if err := detail.LoadCredit(r, prop.ID); err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Finance/CityLedger/Companies/Show", inertia.Props{
		"tab": "rates", "company": detail, "rates": rows,
		"canManage": guards.HasPermission(r, models.PermCompanyManage), "currency": prop.Currency,
		"urls": citycompanies.CompanyURLs(prop.Code, company.ID),
	})
}
