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

type adminPropertyContextKey struct{}

// ScopeAdminProperty sets the property for routes already protected by EnsurePlatformAdmin.
type ScopeAdminProperty struct{}

func (ScopeAdminProperty) Handle(r *web.Request, next web.Next) *web.Response {
	code := strings.ToUpper(strings.TrimSpace(r.PathValue("code")))
	property, err := model.Query[models.Property]().WhereEq("code", code).First(r)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	ctx := context.WithValue(r, propertyContextKey{}, &property)
	return next(r.WithContext(context.WithValue(ctx, adminPropertyContextKey{}, true)))
}

func IsAdminPropertyScope(ctx context.Context) bool {
	admin, _ := ctx.Value(adminPropertyContextKey{}).(bool)
	return admin
}
