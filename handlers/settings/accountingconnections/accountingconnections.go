package accountingconnections

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/accounting"
	"app/guards"
	"app/models"
	"app/services"
)

type connectionForm struct {
	Token              string `json:"access_token"`
	Subdomain          string `json:"subdomain"`
	GuestAccountCode   string `json:"guest_account_code"`
	Environment        string `json:"environment"`
	Enabled            bool   `json:"enabled"`
	PushCompanyBilling bool   `json:"push_company_billing"`
}

func (f *connectionForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Token, rule.Max(400)), rule.Field(&f.Subdomain, rule.Max(63)),
		rule.Field(&f.GuestAccountCode, rule.Max(40)), rule.Field(&f.Environment, rule.Required, rule.In("sandbox", "live")))
}

func Edit(r *web.Request) *web.Response {
	p := guards.CurrentProperty(r)
	connection, err := accounting.Connection(r, p.ID)
	if err != nil {
		return web.Fail(err)
	}
	gateway := services.From(r).Bukku
	return inertia.Render("Accounting/Connection", inertia.Props{
		"connection": connection, "setupStatus": connection.SetupStatus(), "hasCredentials": connection.HasCredentials(),
		"serverConfigured": gateway != nil && gateway.Available(connection.Sandbox), "base": Path(p),
	})
}

func Update(r *web.Request) *web.Response {
	p := guards.CurrentProperty(r)
	form, err := r.Validate[connectionForm]()
	if err != nil {
		return web.Fail(err)
	}
	err = accounting.SaveConnection(r, p, models.CurrentUser(r), accounting.ConnectionInput{
		Token: form.Token, Subdomain: form.Subdomain, GuestAccountCode: form.GuestAccountCode,
		Sandbox: form.Environment == "sandbox", Enabled: form.Enabled, PushCompanyBilling: form.PushCompanyBilling,
	})
	if errors.Is(err, accounting.ErrBillingRequiresJournal) {
		return web.Invalid("push_company_billing", err.Error())
	}
	if errors.Is(err, accounting.ErrConnection) {
		return web.Invalid("accounting", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Bukku connection saved.")
	return web.Redirect(Path(p))
}

func Path(p *models.Property) string {
	return "/p/" + p.Code + "/settings/accounting"
}
