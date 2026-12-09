package routes

import (
	"go.laravel.com/feature"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/aiassistant"
	"app/actions/commissions"
	"app/actions/core"
	"app/actions/operations"
	"app/features"
	"app/guards"
	"app/models"
)

type navItemProp struct {
	Label  string `json:"label"`
	Href   string `json:"href"`
	Area   string `json:"area,omitempty"`
	Detail string `json:"detail,omitempty"`
}

type sharePropertyNavigation struct{}

func (sharePropertyNavigation) Handle(r *web.Request, next web.Next) *web.Response {
	if prop, user := guards.CurrentProperty(r), models.CurrentUser(r); prop != nil && user != nil {
		inertia.Share(r, "auth.property", map[string]string{
			"code": prop.Code, "name": prop.Name, "currency": prop.Currency, "businessDate": prop.BusinessDate.String(),
		})
		inertia.Share(r, "auth.nav", buildPropertyNav(r, prop.Code))
		inertia.Share(r, "auth.switcher", staffSwitcher(r, user.ID))
		if on, err := aiassistant.IsOn(r, prop, models.AIScopeStaff); err == nil && on {
			inertia.Share(r, "staffChatUrl", "/p/"+prop.Code+"/ai/messages")
		}
	}
	return next(r)
}

func buildPropertyNav(r *web.Request, code string) []navItemProp {
	base := "/p/" + code
	var items []navItemProp
	if prop := guards.CurrentProperty(r); prop != nil && prop.Status.IsSetup() {
		if role := guards.CurrentRole(r); role != nil && role.IsOwner() {
			items = append(items, navItemProp{Label: "Property setup", Area: "Settings", Href: base + "/onboarding"})
		}
	}
	if guards.HasPermission(r, models.PermReservationsView) || guards.HasPermission(r, models.PermReportsView) {
		items = append(items, navItemProp{Label: "Dashboard", Area: "Today", Href: base + "/dashboard"})
	}
	if guards.HasPermission(r, models.PermReservationsView) {
		items = append(items,
			navItemProp{Label: "Calendar", Area: "Calendar", Href: base + "/calendar"},
			navItemProp{Label: "Arrivals", Area: "Today", Href: base + "/operations?tab=arrivals"},
			navItemProp{Label: "Departures", Area: "Today", Href: base + "/operations?tab=departures"},
			navItemProp{Label: "Reservations", Area: "Calendar", Href: base + "/stays"},
		)
	}
	items = append(items, facilitiesNav(r, base)...)
	items = append(items, guestServiceNav(r, base)...)
	items = append(items, transportNav(r, base)...)
	if guards.HasPermission(r, models.PermCleaningView) {
		items = append(items, navItemProp{Label: "Cleaning", Area: "Units", Href: base + "/cleaning"})
	}
	if guards.HasPermission(r, models.PermUnitsView) {
		items = append(items, navItemProp{Label: "Units", Area: "Units", Href: base + "/units"})
	}
	if guards.HasPermission(r, models.PermGuestsView) {
		items = append(items, navItemProp{Label: "Guests", Area: "Guests", Href: base + "/guests"})
	}
	if guards.HasPermission(r, models.PermRatesView) {
		items = append(items, navItemProp{Label: "Rates", Area: "Units", Href: base + "/rates/calendar"})
	}
	if prop := guards.CurrentProperty(r); prop != nil && prop.Status == models.PropertyLive && guards.HasPermission(r, models.PermNightAuditRun) {
		items = append(items, navItemProp{Label: "Night audit", Area: "Today", Href: base + "/night-audit"})
	}
	if guards.HasPermission(r, models.PermNotificationsView) {
		items = append(items, navItemProp{Label: "Notifications", Area: "Today", Href: base + "/notifications"})
	}
	if prop := guards.CurrentProperty(r); prop != nil {
		if guards.HasPermission(r, models.PermChannelsView) {
			if active, err := feature.For(prop).Active(r, features.ChannelManager); err == nil && active {
				items = append(items, navItemProp{Label: "Channels", Area: "Settings", Href: base + "/settings/channels"})
			}
		}
		if guards.HasPermission(r, models.PermLocksView) {
			if active, err := feature.For(prop).Active(r, features.DoorLocks); err == nil && active {
				items = append(items, navItemProp{Label: "Door locks", Area: "Units", Href: base + "/settings/door-locks"})
			}
		}
	}
	if role := guards.CurrentRole(r); role != nil && role.IsOwner() && core.CurrentSupportSession(r) == nil {
		items = append(items, navItemProp{Label: "Webhooks", Area: "Settings", Href: base + "/settings/webhooks"})
	}
	if item := bookingNavItem(r, base); item != nil {
		items = append(items, *item)
	}
	if guards.HasPermission(r, models.PermConciergeManage) {
		items = append(items, navItemProp{Label: "Concierge", Area: "Settings", Href: base + "/settings/concierge"})
	}
	if guards.HasPermission(r, models.PermUnitOwnersView) {
		items = append(items, navItemProp{Label: "Unit owners", Area: "Finance", Href: base + "/settings/unit-owners"})
	}
	items = append(items, financeNav(r, base)...)
	if guards.HasPermission(r, models.PermReportsView) {
		items = append(items, navItemProp{Label: "Reports", Area: "Reports", Href: base + "/reports"})
	}
	return append(items, propertySettingsNav(r, base)...)
}

func guestServiceNav(r *web.Request, base string) []navItemProp {
	var items []navItemProp
	if guards.HasPermission(r, models.PermGuestRequestsView) {
		items = append(items, navItemProp{Label: "Requests", Area: "Today", Href: base + "/requests"})
	}
	if item := aiChatsNavItem(r, base); item != nil {
		items = append(items, *item)
	}
	return items
}

func propertySettingsNav(r *web.Request, base string) []navItemProp {
	if !guards.HasPermission(r, models.PermSettingsManage) {
		return nil
	}
	var items []navItemProp
	if item := aiAssistantNavItem(r, base); item != nil {
		items = append(items, *item)
	}
	if prop := guards.CurrentProperty(r); prop != nil {
		if active, err := feature.For(prop).Active(r, features.Facilities); err == nil && active {
			items = append(items,
				navItemProp{Label: "Facilities", Area: "Settings", Href: base + "/settings/facilities"},
				navItemProp{Label: "Activities", Area: "Settings", Href: base + "/settings/activities"},
			)
		}
	}
	items = append(items, navItemProp{Label: "Settings", Area: "Settings", Href: base + "/settings/property"})
	if core.CurrentSupportSession(r) == nil {
		items = append(items, navItemProp{Label: "API tokens", Area: "Settings", Href: base + "/settings/api-tokens"})
	}
	return items
}

func financeNav(r *web.Request, base string) []navItemProp {
	var items []navItemProp
	if guards.HasPermission(r, models.PermCompanyView) {
		items = append(items, navItemProp{Label: "Companies", Area: "Finance", Href: base + "/finance/city-ledger/companies"})
		items = append(items, navItemProp{Label: "AR invoices", Area: "Finance", Href: base + "/finance/city-ledger/invoices"})
		items = append(items, navItemProp{Label: "AR aging", Area: "Finance", Href: base + "/finance/city-ledger/aging"})
	}
	if guards.HasPermission(r, models.PermReportsView) {
		items = append(items, navItemProp{Label: "Folio ledger", Area: "Finance", Href: base + "/reports/folio-ledger"})
	}
	if p := guards.CurrentProperty(r); p != nil && guards.HasPermission(r, models.PermAccountingManage) {
		if active, err := feature.For(p).Active(r, features.AccountingIntegration); err == nil && active {
			items = append(items, navItemProp{Label: "Accounting", Area: "Finance", Href: base + "/settings/accounting"})
		}
	}
	if p := guards.CurrentProperty(r); p != nil && guards.HasPermission(r, models.PermEInvoiceView) {
		if active, err := feature.For(p).Active(r, features.EInvoicing); err == nil && active {
			items = append(items, navItemProp{Label: "E-invoices", Area: "Finance", Href: base + "/finance/e-invoices"})
		}
	}
	if item := payoutsNavItem(r, base); item != nil {
		items = append(items, *item)
	}
	if guards.HasPermission(r, models.PermOwnerStatementsView) {
		items = append(items,
			navItemProp{Label: "Property costs", Area: "Finance", Href: base + "/finance/property-costs"},
			navItemProp{Label: "Statements", Area: "Finance", Href: base + "/finance/owner-statements"},
		)
	}
	return items
}

func payoutsNavItem(r *web.Request, base string) *navItemProp {
	p := guards.CurrentProperty(r)
	if p != nil && guards.HasPermission(r, models.PermPayoutsView) {
		if shown, err := commissions.PayoutsVisible(r, p.ID); err == nil && shown {
			return &navItemProp{Label: "Payouts", Area: "Finance", Href: base + "/finance/payouts"}
		}
	}
	return nil
}

func bookingNavItem(r *web.Request, base string) *navItemProp {
	if guards.HasPermission(r, models.PermBookingWebsiteManage) {
		return &navItemProp{Label: "Booking website", Area: "Settings", Href: base + "/settings/booking-website"}
	}
	if guards.HasPermission(r, models.PermBookingWebsiteAPI) {
		return &navItemProp{Label: "Booking API", Area: "Settings", Href: base + "/settings/booking-website/client"}
	}
	return nil
}

func facilitiesNav(r *web.Request, base string) []navItemProp {
	prop := guards.CurrentProperty(r)
	if prop == nil {
		return nil
	}
	if active, err := feature.For(prop).Active(r, features.Facilities); err != nil || !active {
		return nil
	}
	var items []navItemProp
	if guards.HasPermission(r, models.PermEventsView) {
		items = append(items, navItemProp{Label: "Non-room reservations", Area: "Calendar", Href: base + "/events"})
	}
	if guards.HasPermission(r, models.PermReservationsView) {
		if has, err := operations.PropertyHasActivity(r, prop.ID); err == nil && has {
			items = append(items, navItemProp{Label: "Activity calendar", Area: "Today", Href: base + "/activities"})
		}
	}
	return items
}

func aiAssistantNavItem(r *web.Request, base string) *navItemProp {
	prop := guards.CurrentProperty(r)
	if prop == nil {
		return nil
	}
	if active, err := feature.For(prop).Active(r, features.AiAssistant); err == nil && active {
		return &navItemProp{Label: "AI assistant", Area: "Settings", Href: base + "/settings/ai-assistant"}
	}
	return nil
}
