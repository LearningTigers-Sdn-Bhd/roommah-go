package registrations

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/onboarding"
	"app/actions/platform"
	"app/models"
)

type Registration struct {
	Name         string `json:"name"`
	Email        string `json:"email" transform:"lowercase"`
	Password     string `json:"password"`
	PropertyName string `json:"property_name"`
}

func (f *Registration) Rules() validation.Rules {
	f.Name = strings.TrimSpace(f.Name)
	f.PropertyName = strings.TrimSpace(f.PropertyName)
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(200)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
		rule.Field(&f.PropertyName, rule.Required, rule.Max(200)),
	)
}

func Create(r *web.Request) *web.Response {
	code, _ := r.Session().Value[string](platform.PartnerSignupSessionKey)
	if code != "" {
		if partner, err := model.Query[models.Partner]().WhereEq("signup_code", code).WhereEq("status", models.PartnerActive).First(r); err == nil {
			return inertia.Render("Auth/Register", inertia.Props{"partnerName": partner.Name})
		}
	}
	return inertia.Render("Auth/Register")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Registration]()
	if err != nil {
		return web.Fail(err)
	}
	code, _ := r.Session().Value[string](platform.PartnerSignupSessionKey)
	user, err := onboarding.RegisterPropertyOwner(r, form.Name, form.Email, form.Password, form.PropertyName, code)
	if err != nil {
		return web.Fail(err)
	}
	if user != nil {
		r.Session().Forget(platform.PartnerSignupSessionKey)
		if err := auth.SendVerificationLink(r, user); err != nil {
			r.Report(err)
		}
	}
	inertia.Flash(r, "registrationStatus", "Check your inbox for the next step. If you already have a Roommah account, sign in or reset your password.")
	return web.RedirectRoute("login")
}
