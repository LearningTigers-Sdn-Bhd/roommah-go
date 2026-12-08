package companycredit

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/access"
	"app/actions/core"
	"app/guards"
	"app/handlers/cityledger/citycompanies"
	"app/models"
)

type creditForm struct {
	DirectBillEnabled      bool    `json:"direct_bill_enabled"`
	PaysCollectedTaxes     bool    `json:"pays_collected_taxes"`
	CreditLimit            *string `json:"credit_limit"`
	PaymentTermsDays       *int    `json:"payment_terms_days"`
	PaymentScheduleEnabled *bool   `json:"payment_schedule_enabled"`
	AgentDepositPercent    *int    `json:"agent_deposit_percent"`
	AgentDepositHours      *int    `json:"agent_deposit_hours"`
	AgentFullPaymentDays   *int    `json:"agent_full_payment_days"`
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
	var defaults any
	if settings, err := model.Query[models.PropertySetting]().WhereEq("property_id", prop.ID).First(r); err == nil {
		defaults = map[string]int{
			"depositPercent":  settings.AgentDepositPercent,
			"depositHours":    settings.AgentDepositHours,
			"fullPaymentDays": settings.AgentFullPaymentDays,
		}
	} else if !db.IsNotFound(err) {
		return web.Fail(err)
	}
	detail := citycompanies.BuildDetail(prop.Code, company)
	if err := detail.LoadCredit(r, prop.ID); err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Finance/CityLedger/Companies/Show", inertia.Props{
		"tab":                  "credit",
		"company":              detail,
		"agentPaymentDefaults": defaults,
		"canManage":            guards.HasPermission(r, models.PermCompanyManage),
		"currency":             prop.Currency,
		"urls":                 citycompanies.CompanyURLs(prop.Code, company.ID),
	})
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("company")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[creditForm]()
	if err != nil {
		return web.Fail(err)
	}
	limit, err := access.ParseCreditLimit(form.CreditLimit)
	if err != nil {
		return web.Invalid("credit_limit", err.Error())
	}
	prop := guards.CurrentProperty(r)
	company, _, err := access.UpdateCompanyCredit(r, prop, models.CurrentUser(r), id, access.CompanyCreditInput{
		DirectBillEnabled:      form.DirectBillEnabled,
		PaysCollectedTaxes:     form.PaysCollectedTaxes,
		CreditLimit:            limit,
		PaymentTermsDays:       form.PaymentTermsDays,
		PaymentScheduleEnabled: form.PaymentScheduleEnabled,
		AgentDepositPercent:    form.AgentDepositPercent,
		AgentDepositHours:      form.AgentDepositHours,
		AgentFullPaymentDays:   form.AgentFullPaymentDays,
	})
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, access.ErrCompanyCreditLimit):
		return web.Invalid("credit_limit", err.Error())
	case errors.Is(err, access.ErrCompanyPaymentTerms):
		return web.Invalid("payment_terms_days", err.Error())
	case errors.Is(err, core.ErrAgentPaymentTerms):
		return web.Invalid("agent_deposit_percent", err.Error())
	case err != nil:
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", fmt.Sprintf("%s saved.", company.Name))
	return web.Redirect(fmt.Sprintf("/p/%s/finance/city-ledger/companies/%d/credit", prop.Code, company.ID))
}
