package citycompanies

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
	"app/actions/ledger"
	"app/guards"
	"app/models"
)

type storeForm struct {
	PortalEmail            *string            `json:"portal_email"`
	PortalCancelCutoffDays *int               `json:"portal_cancel_cutoff_days"`
	Name                   string             `json:"name"`
	Type                   models.CompanyType `json:"type"`
	Market                 *string            `json:"market"`
	ContactEmail           *string            `json:"contact_email" transform:"lowercase"`
	ContactPhone           *string            `json:"contact_phone"`
	DirectBillEnabled      bool               `json:"direct_bill_enabled"`
	PaysCollectedTaxes     bool               `json:"pays_collected_taxes"`
	CreditLimit            *string            `json:"credit_limit"`
	PaymentTermsDays       *int               `json:"payment_terms_days"`
}

func (f *storeForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(200)),
		rule.Field(&f.PortalEmail, rule.Email, rule.Max(255)),
		rule.Field(&f.Type, rule.Required, rule.In("corporate", "travel_agent", "government")),
		rule.Field(&f.ContactEmail, rule.Email, rule.Max(255)),
		rule.Field(&f.ContactPhone, rule.Max(40)),
	)
}

func Index(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	list, err := access.ListCompanies(r, prop.ID)
	if err != nil {
		return web.Fail(err)
	}
	ids := make([]int64, 0, len(list))
	for _, company := range list {
		ids = append(ids, company.ID)
	}
	credit, err := ledger.CompanyCreditExposures(r, prop.ID, ids)
	if err != nil {
		return web.Fail(err)
	}
	rows := make([]CompanyRow, 0, len(list))
	for _, company := range list {
		row := BuildRow(prop.Code, company)
		row.Exposure = credit[company.ID].Exposure.String()
		row.OverLimit = credit[company.ID].OverLimit
		rows = append(rows, row)
	}
	return inertia.Render("Finance/CityLedger/Companies/Index", inertia.Props{
		"companies": rows,
		"types":     models.CompanyTypeOptions(),
		"markets":   models.CompanyMarketOptions(),
		"canManage": guards.HasPermission(r, models.PermCompanyManage),
		"currency":  prop.Currency,
		"urls": map[string]string{
			"index": baseURL(prop.Code),
			"bulk":  baseURL(prop.Code) + "/bulk",
		},
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[storeForm]()
	if err != nil {
		return web.Fail(err)
	}
	market, err := parseOptionalMarket(form.Market)
	if err != nil {
		return web.Invalid("market", err.Error())
	}
	limit, err := access.ParseCreditLimit(form.CreditLimit)
	if err != nil {
		return web.Invalid("credit_limit", err.Error())
	}
	prop := guards.CurrentProperty(r)
	created, err := access.CreateCompanyWithPortal(r, prop, models.CurrentUser(r), access.CreateCompanyInput{
		Name: form.Name, Type: form.Type, Market: market,
		ContactEmail: form.ContactEmail, ContactPhone: form.ContactPhone,
		DirectBillEnabled: form.DirectBillEnabled, PaysCollectedTaxes: form.PaysCollectedTaxes,
		CreditLimit: limit, PaymentTermsDays: form.PaymentTermsDays,
	}, form.PortalEmail, form.PortalCancelCutoffDays)
	if err != nil {
		return mapCompanyError(err)
	}
	company := created.Company
	path := fmt.Sprintf("%s/%d", baseURL(prop.Code), company.ID)
	if created.Credential != nil {
		return web.JSON(map[string]any{"url": path + "/portal", "credential": created.Credential}).WithHeader("Cache-Control", "private, no-store")
	}
	if r.Header.Get("X-Roommah-Credential-Handoff") == "1" {
		return web.JSON(map[string]string{"url": path})
	}
	inertia.Flash(r, "toast", fmt.Sprintf("%s added.", company.Name))
	return web.Redirect(path)
}

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("company")
	if err != nil || id <= 0 {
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
	oldSystem, err := companyOldSystem(r, prop, company)
	if err != nil {
		return web.Fail(err)
	}
	detail := BuildDetail(prop.Code, company)
	if err := detail.LoadCredit(r, prop.ID); err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Finance/CityLedger/Companies/Show", inertia.Props{
		"tab":             "details",
		"company":         detail,
		"types":           models.CompanyTypeOptions(),
		"markets":         models.CompanyMarketOptions(),
		"countries":       core.CountryOptions(),
		"canManage":       guards.HasPermission(r, models.PermCompanyManage),
		"currency":        prop.Currency,
		"urls":            CompanyURLs(prop.Code, company.ID),
		"canAddOldSystem": oldSystem != nil,
		"oldSystem":       oldSystem,
	})
}

func parseOptionalMarket(raw *string) (*models.CompanyMarket, error) {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil, nil
	}
	m, ok := models.ParseCompanyMarket(*raw)
	if !ok {
		return nil, access.ErrCompanyMarket
	}
	return &m, nil
}

func mapCompanyError(err error) *web.Response {
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, access.ErrCompanyPortalCutoff):
		return web.Invalid("portal_cancel_cutoff_days", err.Error())
	case errors.Is(err, access.ErrCompanyPortalEmail), errors.Is(err, access.ErrCompanyPortalOtherKind),
		errors.Is(err, access.ErrCompanyPortalUnavailable), errors.Is(err, access.ErrCompanyPortalAlreadyLinked):
		return web.Invalid("portal_email", err.Error())
	case errors.Is(err, access.ErrDuplicateCompany), errors.Is(err, access.ErrCompanyName):
		return web.Invalid("name", err.Error())
	case errors.Is(err, access.ErrCompanyType):
		return web.Invalid("type", err.Error())
	case errors.Is(err, access.ErrCompanyMarket):
		return web.Invalid("market", err.Error())
	case errors.Is(err, core.ErrInvalidPhone):
		return web.Invalid("contact_phone", err.Error())
	case errors.Is(err, access.ErrCompanyCreditLimit):
		return web.Invalid("credit_limit", err.Error())
	case errors.Is(err, access.ErrCompanyPaymentTerms):
		return web.Invalid("payment_terms_days", err.Error())
	default:
		return web.Fail(err)
	}
}
