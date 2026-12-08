package access

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func RedirectAfterLogin(r *web.Request, user *models.User) *web.Response {
	if user.MustChangePassword && user.TemporaryPasswordExpiresAt != nil {
		return web.RedirectRoute("account.password.edit")
	}
	if user.IsAdmin {
		return auth.RedirectIntended("/admin")
	}
	if user.IsCompanyUser {
		if user.EmailVerifiedAt == nil {
			return web.RedirectRoute("verification.notice")
		}
		return auth.RedirectIntended("/portal")
	}
	if user.IsUnitOwner {
		return auth.RedirectIntended("/owner")
	}
	if user.PartnerID != nil {
		return auth.RedirectIntended("/partner")
	}

	if user.EmailVerifiedAt == nil {
		return auth.RedirectIntendedRoute("verification.notice")
	}

	prop := resolveLandingProperty(r, user)
	if prop == nil {
		return auth.RedirectIntended("/")
	}

	return auth.RedirectIntended(PropertyLandingPath(r, prop, user))
}

func PropertyLandingPath(ctx context.Context, prop *models.Property, user *models.User) string {
	perms := userPropertyPermissions(ctx, prop.ID, user.ID)
	base := "/p/" + prop.Code

	switch {
	case prop.Status.IsSetup() && perms[models.PermOnboardingManage]:
		return base + "/onboarding"
	case perms[models.PermReservationsView]:
		return base + "/stays"
	case perms[models.PermCleaningView]:
		return base + "/cleaning"
	case perms[models.PermUnitsView]:
		return base + "/units"
	case perms[models.PermRatesView]:
		return base + "/rates/calendar"
	case perms[models.PermGuestsView]:
		return base + "/guests"
	case perms[models.PermSettingsManage]:
		return base + "/settings/property"
	case perms[models.PermOwnerStatementsView]:
		return base + "/finance/owner-statements"
	case perms[models.PermUnitOwnersView]:
		return base + "/settings/unit-owners"
	case perms[models.PermReportsView]:
		return base + "/reports/police"
	default:
		return "/account/security"
	}
}

func RedirectAfterWebSignIn(r *web.Request, user *models.User) *web.Response {
	if err := RecordSignIn(r, user, models.SignInSucceeded); err != nil {
		return web.Fail(err)
	}
	return RedirectAfterLogin(r, user)
}

func resolveLandingProperty(ctx context.Context, user *models.User) *models.Property {
	if user.LastPropertyID != nil {
		if prop, err := model.Find[models.Property](ctx, *user.LastPropertyID); err == nil {
			return &prop
		}
	}
	if user.PropertyID != nil {
		if prop, err := model.Find[models.Property](ctx, *user.PropertyID); err == nil {
			return &prop
		}
	}

	membership, err := model.Query[models.PropertyMembership]().
		WhereEq("user_id", user.ID).
		WhereNull("deactivated_at").
		OrderBy("id").
		First(ctx)
	if err == nil {
		if prop, err := model.Find[models.Property](ctx, membership.PropertyID); err == nil {
			return &prop
		}
	}

	return nil
}

func userPropertyPermissions(ctx context.Context, propertyID, userID int64) map[models.Permission]bool {
	perms := map[models.Permission]bool{}

	membership, err := model.Query[models.PropertyMembership]().
		WhereEq("property_id", propertyID).
		WhereEq("user_id", userID).
		With("role").
		First(ctx)
	if err != nil || !membership.IsActive() || membership.Role == nil {
		return perms
	}
	if membership.Role.IsOwner() {
		for _, p := range models.AllPermissions() {
			perms[p] = true
		}
		return perms
	}

	rows, err := db.Select[string](ctx, "select permission from role_permissions where role_id = ?", membership.Role.ID)
	if err != nil {
		return perms
	}
	for _, p := range rows {
		perms[models.Permission(p)] = true
	}

	return perms
}
