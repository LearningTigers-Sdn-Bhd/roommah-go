package guards

import (
	"context"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type partnerContextKey struct{}

type RequirePartner struct{}

func (RequirePartner) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil || user.PartnerID == nil || !user.IsActive() {
		return web.Abort(http.StatusNotFound)
	}
	partner, err := model.Query[models.Partner]().WhereEq("id", *user.PartnerID).WhereEq("status", models.PartnerActive).First(r)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	return next(r.WithContext(context.WithValue(r, partnerContextKey{}, &partner)))
}

func CurrentPartner(ctx context.Context) *models.Partner {
	partner, _ := ctx.Value(partnerContextKey{}).(*models.Partner)
	return partner
}
