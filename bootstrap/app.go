package bootstrap

import (
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/feature"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/commissions"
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

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,
		Features:  features.All,

		Services: laravel.BuildServices(services.New),
	}
}

type authUserProp struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Email       string `json:"email"`
	IsAdmin     bool   `json:"isAdmin"`
	IsUnitOwner bool   `json:"isUnitOwner"`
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
	if strings.HasPrefix(r.URL.Path, "/guest/") || strings.HasPrefix(r.URL.Path, "/book/") {
		return props, nil
	}

	user := models.CurrentUser(r)
	if user == nil {
		return props, nil
	}

	if stf := guards.SupportTwoFactorProp(r, user); stf != nil {
		props["supportTwoFactor"] = stf
	}

	authData := map[string]any{
		"user": authUserProp{
			ID:          user.ID,
			Name:        user.Name,
			Email:       user.Email,
			IsAdmin:     user.IsAdmin,
			IsUnitOwner: user.IsUnitOwner,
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
			{Label: "Platform settings", Href: "/admin/settings"},
			{Label: "Properties", Href: "/admin/properties"},
			{Label: "Commissions", Href: "/admin/commissions"},
			{Label: "Booking registry", Href: "/admin/booking-registry"},
			{Label: "Onboarding", Href: "/admin/onboarding"},
		}
	} else if prop := guards.CurrentProperty(r); prop != nil {
		authData["property"] = propToShared(prop)
		authData["nav"] = buildPropertyNav(r, prop.Code)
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

func buildPropertyNav(r *web.Request, code string) []navItemProp {
	base := "/p/" + code
	var items []navItemProp
	if prop := guards.CurrentProperty(r); prop != nil && prop.Status.IsSetup() {
		if role := guards.CurrentRole(r); role != nil && role.IsOwner() {
			items = append(items, navItemProp{Label: "Property setup", Href: base + "/onboarding"})
		}
	}
	if guards.HasPermission(r, models.PermReservationsView) {
		items = append(items,
			navItemProp{Label: "Dashboard", Href: base + "/dashboard"},
			navItemProp{Label: "Calendar", Href: base + "/calendar"},
			navItemProp{Label: "Operations", Href: base + "/operations"},
			navItemProp{Label: "Stays", Href: base + "/stays"},
		)
	}
	if guards.HasPermission(r, models.PermGuestRequestsView) {
		items = append(items, navItemProp{Label: "Requests", Href: base + "/requests"})
	}
	if guards.HasPermission(r, models.PermCleaningView) {
		items = append(items, navItemProp{Label: "Cleaning", Href: base + "/cleaning"})
	}
	if guards.HasPermission(r, models.PermUnitsView) {
		items = append(items, navItemProp{Label: "Units", Href: base + "/units"})
	}
	if guards.HasPermission(r, models.PermGuestsView) {
		items = append(items, navItemProp{Label: "Guests", Href: base + "/guests"})
	}
	if guards.HasPermission(r, models.PermRatesView) {
		items = append(items, navItemProp{Label: "Rates", Href: base + "/rates/calendar"})
	}
	if prop := guards.CurrentProperty(r); prop != nil && prop.Status == models.PropertyLive && guards.HasPermission(r, models.PermNightAuditRun) {
		items = append(items, navItemProp{Label: "Night audit", Href: base + "/night-audit"})
	}
	if guards.HasPermission(r, models.PermNotificationsView) {
		items = append(items, navItemProp{Label: "Notifications", Href: base + "/notifications"})
	}
	if prop := guards.CurrentProperty(r); prop != nil {
		if guards.HasPermission(r, models.PermChannelsView) {
			if active, err := feature.For(prop).Active(r, features.ChannelManager); err == nil && active {
				items = append(items, navItemProp{Label: "Channels", Href: base + "/settings/channels"})
			}
		}
		if guards.HasPermission(r, models.PermLocksView) {
			if active, err := feature.For(prop).Active(r, features.DoorLocks); err == nil && active {
				items = append(items, navItemProp{Label: "Door locks", Href: base + "/settings/door-locks"})
			}
		}
	}
	if item := bookingNavItem(r, base); item != nil {
		items = append(items, *item)
	}
	if guards.HasPermission(r, models.PermConciergeManage) {
		items = append(items, navItemProp{Label: "Concierge", Href: base + "/settings/concierge"})
	}
	if guards.HasPermission(r, models.PermUnitOwnersView) {
		items = append(items, navItemProp{Label: "Unit owners", Href: base + "/settings/unit-owners"})
	}
	items = append(items, financeNav(r, base)...)
	if guards.HasPermission(r, models.PermReportsView) {
		items = append(items, navItemProp{Label: "Reports", Href: base + "/reports"})
	}
	if guards.HasPermission(r, models.PermSettingsManage) {
		items = append(items, navItemProp{Label: "Settings", Href: base + "/settings/property"})
	}
	return items
}

func financeNav(r *web.Request, base string) []navItemProp {
	var items []navItemProp
	if p := guards.CurrentProperty(r); p != nil && guards.HasPermission(r, models.PermAccountingManage) {
		if active, err := feature.For(p).Active(r, features.AccountingIntegration); err == nil && active {
			items = append(items, navItemProp{Label: "Accounting", Href: base + "/settings/accounting"})
		}
	}
	if p := guards.CurrentProperty(r); p != nil && guards.HasPermission(r, models.PermEInvoiceView) {
		if active, err := feature.For(p).Active(r, features.EInvoicing); err == nil && active {
			items = append(items, navItemProp{Label: "E-invoices", Href: base + "/finance/e-invoices"})
		}
	}
	if item := payoutsNavItem(r, base); item != nil {
		items = append(items, *item)
	}
	if guards.HasPermission(r, models.PermOwnerStatementsView) {
		items = append(items,
			navItemProp{Label: "Property costs", Href: base + "/finance/property-costs"},
			navItemProp{Label: "Statements", Href: base + "/finance/owner-statements"},
		)
	}
	return items
}

func payoutsNavItem(r *web.Request, base string) *navItemProp {
	p := guards.CurrentProperty(r)
	if p != nil && guards.HasPermission(r, models.PermPayoutsView) {
		if shown, err := commissions.PayoutsVisible(r, p.ID); err == nil && shown {
			return &navItemProp{Label: "Payouts", Href: base + "/finance/payouts"}
		}
	}
	return nil
}

func bookingNavItem(r *web.Request, base string) *navItemProp {
	if guards.HasPermission(r, models.PermBookingWebsiteManage) {
		return &navItemProp{Label: "Booking website", Href: base + "/settings/booking-website"}
	}
	if guards.HasPermission(r, models.PermBookingWebsiteAPI) {
		return &navItemProp{Label: "Booking API", Href: base + "/settings/booking-website/client"}
	}
	return nil
}

func propToShared(prop *models.Property) authPropertyProp {
	return authPropertyProp{
		Code:         prop.Code,
		Name:         prop.Name,
		Currency:     prop.Currency,
		BusinessDate: prop.BusinessDate.String(),
	}
}
