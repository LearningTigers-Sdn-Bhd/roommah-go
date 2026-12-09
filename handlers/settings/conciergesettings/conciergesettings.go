package conciergesettings

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/guestapp"
	"app/guards"
	"app/models"
)

type SettingsForm struct {
	WalkInEnabled         *bool            `json:"walk_in_enabled"`
	RefundRequestsEnabled *bool            `json:"refund_requests_enabled"`
	TestPaymentsEnabled   *bool            `json:"test_payments_enabled"`
	SecurityDepositAmount *numeric.Decimal `json:"security_deposit_amount"`

	WelcomeMessage        *string `json:"welcome_message"`
	ArrivalInstructions   *string `json:"arrival_instructions"`
	DepartureInstructions *string `json:"departure_instructions"`
	HouseRules            *string `json:"house_rules"`
	EmergencyContact      *string `json:"emergency_contact"`
}

func (f *SettingsForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SecurityDepositAmount, rule.Min(0), rule.Max(9999999999)),
		rule.Field(&f.WelcomeMessage, rule.Max(2000)),
		rule.Field(&f.ArrivalInstructions, rule.Max(2000)),
		rule.Field(&f.DepartureInstructions, rule.Max(2000)),
		rule.Field(&f.HouseRules, rule.Max(4000)),
		rule.Field(&f.EmergencyContact, rule.Max(200)),
	)
}

func Edit(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	settings, err := guestapp.LoadConciergeSettings(r, prop)
	if err != nil {
		return web.Fail(err)
	}
	wifiRows, err := model.Query[models.PropertyWifiNetwork]().
		WhereEq("property_id", prop.ID).OrderByDesc("is_main").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	base := fmt.Sprintf("/p/%s/settings/concierge", prop.Code)
	networks := make([]map[string]any, len(wifiRows))
	for i, w := range wifiRows {
		networks[i] = map[string]any{
			"id":          w.ID,
			"ssid":        w.SSID,
			"hasPassword": w.PasswordEncrypted != nil && *w.PasswordEncrypted != "",
			"note":        w.Note,
			"isMain":      w.IsMain,
			"isActive":    w.IsActive,
			"updateUrl":   fmt.Sprintf("%s/wifi/%d", base, w.ID),
			"deleteUrl":   fmt.Sprintf("%s/wifi/%d", base, w.ID),
		}
	}
	return inertia.Render("Settings/Concierge", inertia.Props{
		"settings": map[string]any{
			"walkInEnabled":         settings.WalkInEnabled,
			"refundRequestsEnabled": settings.RefundRequestsEnabled,
			"testPaymentsEnabled":   settings.TestPaymentsEnabled,
			"securityDepositAmount": settings.SecurityDepositAmount.String(),
			"welcomeMessage":        settings.WelcomeMessage,
			"arrivalInstructions":   settings.ArrivalInstructions,
			"departureInstructions": settings.DepartureInstructions,
			"houseRules":            settings.HouseRules,
			"emergencyContact":      settings.EmergencyContact,
		},
		"wifiNetworks": networks,
		"urls": map[string]string{
			"updateSettings": base,
			"storeWifi":      base + "/wifi",
		},
	})
}

func Update(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	form, err := r.Validate[SettingsForm]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := guestapp.SaveConciergeSettings(r, prop, models.CurrentUser(r), guestapp.ConciergeSettingsInput{
		WalkInEnabled:         form.WalkInEnabled,
		RefundRequestsEnabled: form.RefundRequestsEnabled,
		TestPaymentsEnabled:   form.TestPaymentsEnabled,
		SecurityDepositAmount: form.SecurityDepositAmount,
		WelcomeMessage:        form.WelcomeMessage,
		ArrivalInstructions:   form.ArrivalInstructions,
		DepartureInstructions: form.DepartureInstructions,
		HouseRules:            form.HouseRules,
		EmergencyContact:      form.EmergencyContact,
	}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Concierge settings saved.")
	return web.Redirect(fmt.Sprintf("/p/%s/settings/concierge", prop.Code))
}
