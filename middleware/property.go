package middleware

import (
	"context"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type propertyContextKey struct{}

type EnsurePropertyAccess struct{}

func (EnsurePropertyAccess) Handle(r *web.Request, next web.Next) *web.Response {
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

	if err := auth.Authorize(r, models.AccessProperty(&prop)); err != nil {
		return web.Fail(err)
	}

	ctx := context.WithValue(r, propertyContextKey{}, &prop)
	return next(r.WithContext(ctx))
}

func CurrentProperty(ctx context.Context) *models.Property {
	prop, _ := ctx.Value(propertyContextKey{}).(*models.Property)
	return prop
}
