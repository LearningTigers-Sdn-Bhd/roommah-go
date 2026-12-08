package portalcompanies

import (
	"errors"
	"net/http"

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

type profileForm struct {
	ContactEmail *string `json:"contact_email"`
	ContactPhone *string `json:"contact_phone"`
	BRN          *string `json:"brn"`
	TIN          *string `json:"tin"`
	SST          *string `json:"sst_registration_number"`
	Address1     *string `json:"billing_address_line1"`
	Address2     *string `json:"billing_address_line2"`
	City         *string `json:"billing_city"`
	State        *string `json:"billing_state_code"`
	Postal       *string `json:"billing_postal_code"`
	Country      *string `json:"billing_country_code"`
	Managed      bool    `json:"profile_managed_by_company"`
}

func (f *profileForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ContactEmail, rule.Email, rule.Max(255)),
		rule.Field(&f.ContactPhone, rule.Max(40)),
		rule.Field(&f.BRN, rule.Max(60)),
		rule.Field(&f.TIN, rule.Max(60)),
		rule.Field(&f.SST, rule.Max(60)),
		rule.Field(&f.Address1, rule.Max(200)),
		rule.Field(&f.Address2, rule.Max(200)),
		rule.Field(&f.City, rule.Max(100)),
		rule.Field(&f.State, rule.Max(60)),
		rule.Field(&f.Postal, rule.Max(20)),
		rule.Field(&f.Country, rule.Max(2)),
	)
}

func Show(r *web.Request) *web.Response {
	scope := guards.CurrentPortal(r)
	c := scope.Company
	return inertia.Render("Portal/Company", inertia.Props{
		"name": c.Name, "status": c.Status.Label(), "companyType": c.Type.Label(),
		"profile": profileForm{ContactEmail: c.ContactEmail, ContactPhone: c.ContactPhone, BRN: c.BRN, TIN: c.TIN,
			SST: c.SSTRegistrationNumber, Address1: c.BillingAddressLine1, Address2: c.BillingAddressLine2,
			City: c.BillingCity, State: c.BillingStateCode, Postal: c.BillingPostalCode,
			Country: c.BillingCountryCode, Managed: c.ProfileManagedByCompany},
		"countries": core.CountryOptions(),
	})
}

func Update(r *web.Request) *web.Response {
	f, err := r.Validate[profileForm]()
	if err != nil {
		return web.Fail(err)
	}
	scope := guards.CurrentPortal(r)
	err = access.UpdateCompanyPortalProfile(r, &scope.Property, models.CurrentUser(r), scope.Company.ID, access.CompanyPortalProfile{
		ContactEmail: f.ContactEmail, ContactPhone: f.ContactPhone, ManagedByCompany: f.Managed,
		CompanyBillingInput: access.CompanyBillingInput{
			BRN: f.BRN, TIN: f.TIN, SSTRegistrationNumber: f.SST, BillingAddressLine1: f.Address1,
			BillingAddressLine2: f.Address2, BillingCity: f.City, BillingStateCode: f.State,
			BillingPostalCode: f.Postal, BillingCountryCode: f.Country,
		},
	})
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, core.ErrInvalidPhone):
		return web.Invalid("contact_phone", err.Error())
	case errors.Is(err, core.ErrInvalidCountry):
		return web.Invalid("billing_country_code", err.Error())
	case err != nil:
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Company details saved.")
	return web.Redirect("/portal/" + scope.Property.Code + "/company")
}
