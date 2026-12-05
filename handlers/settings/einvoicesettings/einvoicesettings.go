package einvoicesettings

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/einvoice"
	"app/guards"
	"app/handlers/folio/folioeinvoices"
	"app/models"
	"app/services"
)

type settingsForm struct {
	Enabled             bool   `json:"enabled"`
	SendOnClose         bool   `json:"send_on_close"`
	Consolidate         bool   `json:"consolidate"`
	Environment         string `json:"environment"`
	ConfirmLive         bool   `json:"confirm_live"`
	ClientID            string `json:"client_id"`
	Secret              string `json:"client_secret"`
	Certificate         string `json:"certificate"`
	SigningKey          string `json:"signing_key"`
	MSIC                string `json:"msic"`
	BusinessDescription string `json:"business_description"`
	SSTNumber           string `json:"sst_number"`
	TourismTaxNumber    string `json:"tourism_tax_number"`
	SupplierName        string `json:"supplier_name"`
	SupplierTIN         string `json:"supplier_tin"`
	SupplierBRN         string `json:"supplier_brn"`
	SupplierStreet      string `json:"supplier_street"`
	SupplierCity        string `json:"supplier_city"`
	SupplierPostcode    string `json:"supplier_postcode"`
	SupplierState       string `json:"supplier_state"`
	SupplierEmail       string `json:"supplier_email"`
	SupplierPhone       string `json:"supplier_phone"`
}

func (f *settingsForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Environment, rule.Required, rule.In("sandbox", "live")),
		rule.Field(&f.ClientID, rule.Max(300)), rule.Field(&f.Secret, rule.Max(300)),
		rule.Field(&f.Certificate, rule.Max(24000)), rule.Field(&f.SigningKey, rule.Max(24000)),
		rule.Field(&f.MSIC, rule.Max(5)), rule.Field(&f.BusinessDescription, rule.Max(250)),
		rule.Field(&f.SSTNumber, rule.Max(50)), rule.Field(&f.TourismTaxNumber, rule.Max(50)),
		rule.Field(&f.SupplierName, rule.Max(250)), rule.Field(&f.SupplierTIN, rule.Max(24)),
		rule.Field(&f.SupplierBRN, rule.Max(50)), rule.Field(&f.SupplierStreet, rule.Max(250)),
		rule.Field(&f.SupplierCity, rule.Max(100)), rule.Field(&f.SupplierPostcode, rule.Max(10)),
		rule.Field(&f.SupplierState, rule.Max(40)), rule.Field(&f.SupplierEmail, rule.Email, rule.Max(250)),
		rule.Field(&f.SupplierPhone, rule.Max(50)))
}

func Edit(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	settings, err := einvoice.Settings(r, prop.ID)
	if err != nil {
		return web.Fail(err)
	}
	gateway := services.From(r).MyInvois
	return inertia.Render("EInvoices/Settings", inertia.Props{
		"settings": settings, "ready": einvoice.Ready(r, prop, settings),
		"missing":          einvoice.SupplierGaps(prop, settings),
		"hasCredentials":   settings.HasCredentials(),
		"serverConfigured": gateway != nil && gateway.Available(settings.Sandbox),
		"canManage":        guards.HasPermission(r, models.PermEInvoiceManage),
		"action":           "/p/" + prop.Code + "/settings/e-invoicing",
		"registerUrl":      "/p/" + prop.Code + "/finance/e-invoices",
	})
}

func Update(r *web.Request) *web.Response {
	p := guards.CurrentProperty(r)
	form, err := r.Validate[settingsForm]()
	if err != nil {
		return web.Fail(err)
	}
	err = einvoice.SaveSettings(r, p, models.CurrentUser(r), einvoice.SettingsInput{
		Enabled: form.Enabled, SendOnClose: form.SendOnClose, Consolidate: form.Consolidate,
		Sandbox: form.Environment == "sandbox", ConfirmLive: form.ConfirmLive,
		ClientID: form.ClientID, Secret: form.Secret, Certificate: form.Certificate, SigningKey: form.SigningKey,
		MSIC: form.MSIC, BusinessDescription: form.BusinessDescription, SSTNumber: form.SSTNumber, TourismTaxNumber: form.TourismTaxNumber,
		SupplierName: form.SupplierName, SupplierTIN: form.SupplierTIN, SupplierBRN: form.SupplierBRN,
		SupplierStreet: form.SupplierStreet, SupplierCity: form.SupplierCity, SupplierPostcode: form.SupplierPostcode, SupplierState: form.SupplierState,
		SupplierEmail: form.SupplierEmail, SupplierPhone: form.SupplierPhone,
	})
	if err != nil {
		return folioeinvoices.Failure(err)
	}
	inertia.Flash(r, "toast", "E-invoice settings saved.")
	return web.Redirect("/p/" + p.Code + "/settings/e-invoicing")
}
