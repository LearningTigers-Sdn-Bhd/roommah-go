package bootstrap

import (
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/core"
	"app/actions/owners"
	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/features"
	"app/guards"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Replace(middleware.HandleCORS{Paths: []string{"api/version", "api/webhooks/*"}})
			m.Web.Append(auth.Session[models.User]{})
			m.Web.Append(guards.LogoutDeactivatedUsers{})
			m.Web.Append(guards.RequireTemporaryPasswordChange{})
			m.Web.Append(useSupportSession{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views:  resources.Views,
		Errors: web.Errors{DontFlash: []string{"id_number", "ic_number", "number", "photo_base64", "tin", "id_value", "lines.*.guests.*.id_number", "key"}},

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,
		Features:  features.All,
		Register:  registerApplication,

		Services: laravel.BuildServices(services.New),
	}
}

func registerApplication(registrar *laravel.Registrar) error {
	if env := registrar.Config().App.Env; env == "local" || env == "demo" {
		registrar.Seeders(seeders.AdminSeeder(registrar.Env().String("ADMIN_EMAIL", ""), registrar.Env().String("ADMIN_PASSWORD", "")))
	}
	if registrar.Config().App.Env == "demo" {
		registrar.Seeders(seeders.DemoSeeder(registrar.Env().String("DEMO_PASSWORD", "")))
	}
	return registerMailers(registrar)
}

type authUserProp struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	Email         string `json:"email"`
	IsAdmin       bool   `json:"isAdmin"`
	IsCompanyUser bool   `json:"isCompanyUser"`
	IsUnitOwner   bool   `json:"isUnitOwner"`
}

type authPropertyProp struct {
	Code         string `json:"code"`
	Name         string `json:"name"`
	Currency     string `json:"currency"`
	BusinessDate string `json:"businessDate"`
}

type navItemProp struct {
	Label string `json:"label"`
	Href  string `json:"href"`
}

func share(r *web.Request) (inertia.Props, error) {
	props := inertia.Props{
		"name":             config.From(r).App.Name,
		"status":           r.Session().Get("status"),
		"toast":            r.Session().Get("toast"),
		"supportTwoFactor": nil,
		"auth":             map[string]any{"user": nil, "property": nil, "nav": []navItemProp{}},
	}
	if strings.HasPrefix(r.URL.Path, "/guest/") || strings.HasPrefix(r.URL.Path, "/book/") || strings.HasPrefix(r.URL.Path, "/stay/") {
		return props, nil
	}

	user := models.CurrentUser(r)
	if user == nil {
		return props, nil
	}
	if session := core.CurrentSupportSession(r); session != nil {
		props["supportSession"] = map[string]any{
			"staff": user.Name, "reason": session.Reason, "expiresAt": session.ExpiresAt,
		}
	}

	if stf := guards.SupportTwoFactorProp(r, user); stf != nil {
		props["supportTwoFactor"] = stf
	}

	authData := map[string]any{
		"user": authUserProp{
			ID:            user.ID,
			Name:          user.Name,
			Email:         user.Email,
			IsAdmin:       user.IsAdmin,
			IsUnitOwner:   user.IsUnitOwner,
			IsCompanyUser: user.IsCompanyUser,
		},
		"property": nil,
		"nav":      []navItemProp{},
	}

	if user.IsUnitOwner {
		props["ownerPortal"] = buildOwnerPortalShared(r, user)
		props["auth"] = authData
		return props, nil
	}

	if user.IsAdmin && strings.HasPrefix(r.URL.Path, "/admin") {
		authData["nav"] = []navItemProp{
			{Label: "Dashboard", Href: "/admin"},
			{Label: "Platform settings", Href: "/admin/settings"},
			{Label: "Properties", Href: "/admin/properties"},
			{Label: "Partners", Href: "/admin/partners"},
			{Label: "Enquiries", Href: "/admin/enquiries"},
			{Label: "Sign-in log", Href: "/admin/sign-in-log"},
			{Label: "Commissions", Href: "/admin/commissions"},
			{Label: "Booking registry", Href: "/admin/booking-registry"},
			{Label: "Onboarding", Href: "/admin/onboarding"},
		}
	} else if user.PartnerID != nil {
		authData["nav"] = []navItemProp{{Label: "Properties", Href: "/partner"}}
	} else if user.PropertyID != nil && !strings.HasPrefix(r.URL.Path, "/g/") {
		if prop, err := model.Find[models.Property](r, *user.PropertyID); err == nil {
			authData["property"] = propToShared(&prop)
		}
	}

	props["auth"] = authData
	return props, nil
}

func buildOwnerPortalShared(r *web.Request, user *models.User) map[string]any {
	properties, _ := owners.ListOwnerPropertySwitcher(r, user.ID)
	var currentProp any
	var nav []navItemProp

	prop := guards.CurrentOwnerProperty(r)
	if prop == nil && strings.HasPrefix(r.URL.Path, "/owner/") {
		seg := strings.SplitN(strings.TrimPrefix(r.URL.Path, "/owner/"), "/", 2)[0]
		code := strings.ToUpper(strings.TrimSpace(seg))
		for _, item := range properties {
			if item.Code == code {
				if found, err := model.Query[models.Property]().WhereEq("code", code).First(r); err == nil {
					prop = &found
				}
				break
			}
		}
	}

	if prop != nil {
		currentProp = propToShared(prop)
		base := "/owner/" + prop.Code
		nav = []navItemProp{
			{Label: "Dashboard", Href: base},
			{Label: "Calendar", Href: base + "/calendar"},
			{Label: "Stays", Href: base + "/stays"},
			{Label: "Statements", Href: base + "/statements"},
			{Label: "Payouts", Href: base + "/payouts"},
			{Label: "Bank details", Href: base + "/bank"},
		}
	}
	return map[string]any{
		"property":   currentProp,
		"properties": properties,
		"nav":        nav,
	}
}

func propToShared(prop *models.Property) authPropertyProp {
	return authPropertyProp{
		Code:         prop.Code,
		Name:         prop.Name,
		Currency:     prop.Currency,
		BusinessDate: prop.BusinessDate.String(),
	}
}
