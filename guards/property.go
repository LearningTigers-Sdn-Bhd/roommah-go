package guards

import (
	"context"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type propertyContextKey struct{}
type permissionsContextKey struct{}
type roleContextKey struct{}

type EnsurePropertyAccess struct{}

func (EnsurePropertyAccess) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil || !user.IsActive() || user.IsUnitOwner || user.IsCompanyUser {
		return web.Abort(http.StatusNotFound)
	}

	code := strings.ToUpper(strings.TrimSpace(r.PathValue("code")))
	if code == "" {
		return web.Abort(http.StatusNotFound)
	}

	prop, err := model.Query[models.Property]().WhereEq("code", code).First(r)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	perms, role, allowed, err := resolvePropertyAccess(r, &prop, user)
	if err != nil {
		return web.Fail(err)
	}
	if !allowed {
		return web.Abort(http.StatusNotFound)
	}
	if prop.Status == models.PropertySuspended {
		return web.Abort(http.StatusForbidden)
	}

	if r.Method == http.MethodGet && (user.LastPropertyID == nil || *user.LastPropertyID != prop.ID) {
		_, _ = db.Exec(r, "update users set last_property_id = ? where id = ?", prop.ID, user.ID)
	}

	ctx := context.WithValue(r, propertyContextKey{}, &prop)
	ctx = context.WithValue(ctx, permissionsContextKey{}, perms)
	ctx = context.WithValue(ctx, roleContextKey{}, role)
	return next(r.WithContext(ctx))
}

func resolvePropertyAccess(ctx context.Context, prop *models.Property, user *models.User) (map[models.Permission]bool, *models.Role, bool, error) {
	membership, err := model.Query[models.PropertyMembership]().
		WhereEq("property_id", prop.ID).
		WhereEq("user_id", user.ID).
		With("role").
		First(ctx)
	if err == nil {
		if !membership.IsActive() {
			return nil, nil, false, nil
		}
		perms, err := loadRolePermissions(ctx, membership.Role)
		return perms, membership.Role, true, err
	}
	if db.IsNotFound(err) {
		return nil, nil, false, nil
	}

	return nil, nil, false, err
}

func UserHasPropertyPermission(ctx context.Context, prop *models.Property, user *models.User, permission models.Permission) (bool, error) {
	if user == nil || !user.IsActive() || user.IsUnitOwner || user.IsCompanyUser {
		return false, nil
	}
	permissions, _, allowed, err := resolvePropertyAccess(ctx, prop, user)
	return allowed && permissions[permission], err
}

func loadRolePermissions(ctx context.Context, role *models.Role) (map[models.Permission]bool, error) {
	perms := map[models.Permission]bool{}
	if role == nil {
		return perms, nil
	}
	if role.IsOwner() {
		for _, p := range models.AllPermissions() {
			perms[p] = true
		}
		return perms, nil
	}

	rows, err := db.Select[string](ctx, "select permission from role_permissions where role_id = ?", role.ID)
	if err != nil {
		return nil, err
	}
	for _, p := range rows {
		perms[models.Permission(p)] = true
	}

	return perms, nil
}

func CurrentProperty(ctx context.Context) *models.Property {
	prop, _ := ctx.Value(propertyContextKey{}).(*models.Property)
	return prop
}

func CurrentRole(ctx context.Context) *models.Role {
	role, _ := ctx.Value(roleContextKey{}).(*models.Role)
	return role
}

func HasPermission(ctx context.Context, perm models.Permission) bool {
	perms, _ := ctx.Value(permissionsContextKey{}).(map[models.Permission]bool)
	return perms[perm]
}

type RequirePermission struct {
	Permission models.Permission
}

func (m RequirePermission) Handle(r *web.Request, next web.Next) *web.Response {
	if !HasPermission(r, m.Permission) {
		return web.Abort(http.StatusForbidden)
	}

	return next(r)
}
