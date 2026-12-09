package bootstrap

import (
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/core"
	"app/actions/platform"
	"app/models"
)

type useSupportSession struct{}

func (useSupportSession) Handle(r *web.Request, next web.Next) *web.Response {
	id, ok := r.Session().Value[int64](platform.SupportSessionKey)
	if !ok {
		return next(r)
	}
	admin := models.CurrentUser(r)
	if admin == nil || !admin.IsAdmin || !admin.IsActive() {
		r.Session().Forget(platform.SupportSessionKey)
		return next(r)
	}
	if r.RouteIs("support.sessions.destroy") {
		return next(r)
	}
	session, err := rScopedSupportSession(r, id, admin.ID)
	if db.IsNotFound(err) {
		r.Session().Forget(platform.SupportSessionKey)
		return web.Redirect("/admin")
	}
	if err != nil {
		return web.Fail(err)
	}
	if !session.ExpiresAt.After(date.Now(r)) {
		return expireSupportRequest(r, &session)
	}
	prop, err := model.Find[models.Property](r, session.PropertyID)
	if err != nil {
		return web.Fail(err)
	}
	staff, err := platform.SupportUser(r, prop.ID, session.StaffID)
	if db.IsNotFound(err) || prop.Status == models.PropertySuspended {
		return expireSupportRequest(r, &session)
	}
	if err != nil {
		return web.Fail(err)
	}
	return serveSupportRequest(r, next, &session, &prop, &staff)
}

func rScopedSupportSession(r *web.Request, id, adminID int64) (models.SupportSession, error) {
	return model.Query[models.SupportSession]().WhereEq("id", id).WhereEq("admin_id", adminID).WhereNull("ended_at").First(r)
}

func expireSupportRequest(r *web.Request, session *models.SupportSession) *web.Response {
	if err := platform.EndSupportSession(r, session.ID, session.AdminID); err != nil {
		return web.Fail(err)
	}
	r.Session().Forget(platform.SupportSessionKey)
	r.Session().Regenerate()
	return web.Redirect("/admin")
}

func serveSupportRequest(r *web.Request, next web.Next, session *models.SupportSession, prop *models.Property, staff *models.User) *web.Response {
	ctx := auth.WithUser(core.WithSupportSession(r, session), staff)
	route := r.Route().Name
	if err := core.LogActivity(ctx, &prop.ID, nil, "support.request", "support_session", session.ID, map[string]any{
		"route": route, "method": r.Method,
	}); err != nil {
		return web.Fail(err)
	}
	code := "/p/" + strings.ToUpper(strings.TrimSpace(r.PathValue("code"))) + "/"
	if !strings.HasPrefix(r.URL.Path, "/p/") || code != "/p/"+prop.Code+"/" || supportRouteBlocked(r) {
		return web.Abortf(http.StatusForbidden, "This action is unavailable during support access. End the session to continue.")
	}
	return next(r.WithContext(ctx))
}

func supportRouteBlocked(r *web.Request) bool {
	if r.RouteIs("onboarding.go-live.*", "settings.unit-owners.*", "booking-website.client.*", "settings.api-tokens.*", "settings.webhooks.*", "settings.kiosks.*") ||
		r.Is("p/*/finance/payouts/account", "p/*/settings/support") {
		return true
	}
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		return false
	}
	return r.Is(
		"p/*/settings/staff", "p/*/settings/staff/*", "p/*/settings/roles", "p/*/settings/roles/*",
		"p/*/settings/invitations", "p/*/settings/invitations/*", "p/*/settings/accounting*",
		"p/*/settings/einvoicing*", "p/*/settings/door-locks*", "p/*/settings/booking-website/client*",
	)
}
