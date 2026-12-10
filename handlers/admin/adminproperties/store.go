package adminproperties

import (
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/access"
	"app/actions/onboarding"
	"app/models"
)

type StoreProperty struct {
	Name            string  `json:"name"`
	PropertyType    *string `json:"property_type"`
	CountryCode     *string `json:"country_code" transform:"uppercase"`
	OwnerName       *string `json:"owner_name"`
	OwnerEmail      *string `json:"owner_email" transform:"lowercase"`
	Setup           *string `json:"setup"`
	InitialPassword *string `json:"initial_password"`
	EmailVerified   *bool   `json:"email_verified"`
}

func (f *StoreProperty) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(200)),
		rule.Field(&f.CountryCode, rule.Size(2)),
		rule.Field(&f.OwnerName, rule.Max(200)),
		rule.Field(&f.OwnerEmail, rule.Email, rule.Max(255)),
	)
}

type ownerChoice struct {
	name, email, password  string
	withPassword, verified bool
}

func (f *StoreProperty) owner() ownerChoice {
	pick := func(s *string) string {
		if s == nil {
			return ""
		}
		return strings.TrimSpace(*s)
	}
	o := ownerChoice{name: pick(f.OwnerName), email: pick(f.OwnerEmail), withPassword: pick(f.Setup) == "password"}
	if f.InitialPassword != nil {
		o.password = *f.InitialPassword
	}
	o.verified = o.withPassword && f.EmailVerified != nil && *f.EmailVerified
	return o
}

// Store creates the property and, when an owner email is given, the first owner in the same step: either an
// emailed setup link or an account with the initial password the admin typed.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreProperty]()
	if err != nil {
		return web.Fail(err)
	}
	propertyType, ok := parseType(form.PropertyType)
	if !ok {
		return web.Invalid("property_type", "Choose a property type from the list.")
	}
	owner := form.owner()
	if res := checkOwner(r, owner); res != nil {
		return res
	}

	country, currency := "MY", "MYR"
	if form.CountryCode != nil && *form.CountryCode != "" {
		var err error
		if country, currency, err = onboarding.CountryDefaults(*form.CountryCode); err != nil {
			return web.Invalid("country_code", "Choose a country from the list.")
		}
	}
	prop, err := onboarding.CreateProperty(r, models.CurrentUser(r), onboarding.CreatePropertyInput{
		Name: form.Name, PropertyType: propertyType, CountryCode: country, Currency: currency, Prefix: "RM",
	})
	if err != nil {
		return web.Fail(err)
	}

	message := fmt.Sprintf("Property %s (%s) created.", prop.Name, prop.Code)
	if owner.email != "" {
		extra, err := addOwner(r, prop.Code, owner)
		if err != nil {
			return web.Fail(err)
		}
		message += extra
	}
	inertia.Flash(r, "toast", message)
	return web.Redirect("/admin/properties/" + prop.Code)
}

// checkOwner refuses a bad owner before anything is created, so a mistake leaves no half-made property behind.
func checkOwner(r *web.Request, o ownerChoice) *web.Response {
	if o.email == "" {
		return nil
	}
	if o.name == "" {
		return web.Invalid("owner_name", "Enter the owner's name.")
	}
	if o.withPassword && len(o.password) < 8 {
		return web.Invalid("initial_password", "Use at least 8 characters.")
	}
	taken, err := model.Query[models.User]().WhereEq("email", o.email).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if taken > 0 {
		return web.Invalid("owner_email", "This email already has a Roommah account. Use another email for the first owner.")
	}
	return nil
}

func addOwner(r *web.Request, code string, o ownerChoice) (string, error) {
	admin := models.CurrentUser(r)
	if !o.withPassword {
		err := onboarding.InviteFirstOwner(r, code, admin, o.email, o.name)
		if errors.Is(err, access.ErrEmailAlreadyRegistered) {
			return " The invitation was not sent because that email already has an account. Use Manage, then Invite owner.", nil
		}
		return " Owner invitation sent to " + o.email + ".", err
	}
	user, err := onboarding.CreateFirstOwner(r, code, admin, o.name, o.email, o.password, o.verified)
	if errors.Is(err, access.ErrEmailAlreadyRegistered) {
		return " The owner account was not created because that email already has an account. Use Manage, then Invite owner.", nil
	}
	if err != nil {
		return "", err
	}
	if o.verified {
		return " Owner account created for " + o.email + ". Share the password with them separately.", nil
	}
	if err := auth.SendVerificationLink(r, &user); err != nil {
		return "", err
	}
	return " Owner account created for " + o.email + ". Share the password with them separately; they also get an email to verify their address.", nil
}

func parseType(raw *string) (*models.PropertyType, bool) {
	if raw == nil || *raw == "" {
		return nil, true
	}
	for _, option := range models.PropertyTypeOptions() {
		if option.Value == *raw {
			kind := models.PropertyType(option.Value)
			return &kind, true
		}
	}
	return nil, false
}
