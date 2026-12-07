package companies

import (
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/access"
	"app/actions/core"
	"app/guards"
	"app/models"
)

type companyForm struct {
	Name                   string               `json:"name"`
	ContactEmail           *string              `json:"contact_email" transform:"lowercase"`
	Status                 models.CompanyStatus `json:"status"`
	DirectBillEnabled      bool                 `json:"direct_bill_enabled"`
	PaymentScheduleEnabled bool                 `json:"payment_schedule_enabled"`
	AgentDepositPercent    *int                 `json:"agent_deposit_percent"`
	AgentDepositHours      *int                 `json:"agent_deposit_hours"`
	AgentFullPaymentDays   *int                 `json:"agent_full_payment_days"`
}

func (f *companyForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(200)),
		rule.Field(&f.ContactEmail, rule.Email, rule.Max(255)),
	)
}

func Store(r *web.Request) *web.Response {
	return save(r, 0)
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("company")
	if err != nil {
		return web.Fail(err)
	}
	return save(r, id)
}

func save(r *web.Request, id int64) *web.Response {
	form, err := r.Validate[companyForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	err = access.SaveCompany(r, prop, models.CurrentUser(r), id, models.Company{
		Name: form.Name, ContactEmail: form.ContactEmail, Status: form.Status, DirectBillEnabled: form.DirectBillEnabled,
		PaymentScheduleEnabled: form.PaymentScheduleEnabled, AgentDepositPercent: form.AgentDepositPercent,
		AgentDepositHours: form.AgentDepositHours, AgentFullPaymentDays: form.AgentFullPaymentDays,
	})
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, access.ErrDuplicateCompany), errors.Is(err, access.ErrCompanyName):
		return web.Invalid("name", err.Error())
	case errors.Is(err, access.ErrCompanyStatus):
		return web.Invalid("status", err.Error())
	case errors.Is(err, core.ErrAgentPaymentTerms):
		return web.Invalid("agent_deposit_percent", err.Error())
	case err != nil:
		return web.Fail(err)
	default:
		return web.Redirect("/p/" + prop.Code + "/settings/agent-payments")
	}
}
