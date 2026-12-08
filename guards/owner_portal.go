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

type ownerPropertyContextKey struct{}
type ownerLinkContextKey struct{}
type ownerRecordContextKey struct{}

type EnsureUnitOwnerPortal struct{}

func (EnsureUnitOwnerPortal) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil || !user.IsActive() || !user.IsUnitOwner || user.IsCompanyUser {
		return web.Abort(http.StatusNotFound)
	}

	return next(r)
}

type EnsureUnitOwnerProperty struct{}

func (EnsureUnitOwnerProperty) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil || !user.IsActive() || !user.IsUnitOwner || user.IsCompanyUser {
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
	if prop.Status != models.PropertyLive {
		return web.Abort(http.StatusNotFound)
	}

	link, err := model.Query[models.UnitOwnerUser]().
		WhereEq("property_id", prop.ID).
		WhereEq("user_id", user.ID).
		WhereEq("status", models.OwnerLinkActive).
		First(r)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	owner, err := model.Query[models.UnitOwner]().
		WhereEq("id", link.UnitOwnerID).
		WhereEq("property_id", prop.ID).
		WhereNull("archived_at").
		First(r)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	ctx := context.WithValue(r, ownerPropertyContextKey{}, &prop)
	ctx = context.WithValue(ctx, ownerLinkContextKey{}, &link)
	ctx = context.WithValue(ctx, ownerRecordContextKey{}, &owner)
	return next(r.WithContext(ctx))
}

func CurrentOwnerProperty(ctx context.Context) *models.Property {
	prop, _ := ctx.Value(ownerPropertyContextKey{}).(*models.Property)
	return prop
}

func CurrentOwnerLink(ctx context.Context) *models.UnitOwnerUser {
	link, _ := ctx.Value(ownerLinkContextKey{}).(*models.UnitOwnerUser)
	return link
}

func CurrentUnitOwner(ctx context.Context) *models.UnitOwner {
	owner, _ := ctx.Value(ownerRecordContextKey{}).(*models.UnitOwner)
	return owner
}
