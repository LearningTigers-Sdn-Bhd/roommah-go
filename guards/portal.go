package guards

import (
	"context"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type EnsureCompanyUser struct{}

func (EnsureCompanyUser) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil || !user.IsActive() || !user.IsCompanyUser {
		return web.Abort(http.StatusNotFound)
	}
	return next(r)
}

type portalContextKey struct{}

type PortalScope struct {
	Property models.Property
	Company  models.Company
}

type EnsurePortalAccess struct{}

func (EnsurePortalAccess) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	code := strings.ToUpper(strings.TrimSpace(r.PathValue("code")))
	prop, err := model.Query[models.Property]().WhereEq("code", code).WhereEq("status", models.PropertyLive).First(r)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	company, err := db.SelectOne[models.Company](r, `
		select c.* from companies c join company_users l on l.property_id = c.property_id and l.company_id = c.id
		where c.property_id = ? and l.user_id = ? and l.status = ?
	`, prop.ID, user.ID, models.CompanyUserActive)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Share(r, "companyPortalProperty", map[string]string{
		"code": prop.Code, "name": prop.Name, "currency": prop.Currency, "businessDate": prop.BusinessDate.String(),
	})
	return next(r.WithContext(context.WithValue(r, portalContextKey{}, PortalScope{Property: prop, Company: company})))
}

func CurrentPortal(ctx context.Context) PortalScope {
	scope, _ := ctx.Value(portalContextKey{}).(PortalScope)
	return scope
}
