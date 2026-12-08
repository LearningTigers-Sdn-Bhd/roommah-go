package companydetails

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/access"
	"app/actions/core"
	"app/guards"
	"app/models"
)

type detailsForm struct {
	Name         string             `json:"name"`
	Type         models.CompanyType `json:"type"`
	Market       *string            `json:"market"`
	ContactEmail *string            `json:"contact_email" transform:"lowercase"`
	ContactPhone *string            `json:"contact_phone"`
}

func (f *detailsForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(200)),
		rule.Field(&f.Type, rule.Required, rule.In("corporate", "travel_agent", "government")),
		rule.Field(&f.ContactEmail, rule.Email, rule.Max(255)),
		rule.Field(&f.ContactPhone, rule.Max(40)),
	)
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("company")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[detailsForm]()
	if err != nil {
		return web.Fail(err)
	}
	var market *models.CompanyMarket
	if form.Market != nil && strings.TrimSpace(*form.Market) != "" {
		parsed, ok := models.ParseCompanyMarket(*form.Market)
		if !ok {
			return web.Invalid("market", access.ErrCompanyMarket.Error())
		}
		market = &parsed
	}
	prop := guards.CurrentProperty(r)
	company, _, err := access.UpdateCompanyDetails(r, prop, models.CurrentUser(r), id, access.CompanyDetailsInput{
		Name: form.Name, Type: form.Type, Market: market,
		ContactEmail: form.ContactEmail, ContactPhone: form.ContactPhone,
	})
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, access.ErrDuplicateCompany), errors.Is(err, access.ErrCompanyName):
		return web.Invalid("name", err.Error())
	case errors.Is(err, access.ErrCompanyType):
		return web.Invalid("type", err.Error())
	case errors.Is(err, access.ErrCompanyMarket):
		return web.Invalid("market", err.Error())
	case errors.Is(err, core.ErrInvalidPhone):
		return web.Invalid("contact_phone", err.Error())
	case err != nil:
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", fmt.Sprintf("%s saved.", company.Name))
	return web.Redirect(fmt.Sprintf("/p/%s/finance/city-ledger/companies/%d", prop.Code, company.ID))
}
