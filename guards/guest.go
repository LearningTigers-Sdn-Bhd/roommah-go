package guards

import (
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type EnsureGuestIsNotMerged struct{}

func (EnsureGuestIsNotMerged) Handle(r *web.Request, next web.Next) *web.Response {
	if r.PathValue("guest") == "" {
		return next(r)
	}
	id, err := r.PathInt("guest")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	prop := CurrentProperty(r)
	guest, err := model.Query[models.Guest]().WhereEq("property_id", prop.ID).WhereEq("id", id).First(r)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	if guest.MergedIntoID == nil {
		return next(r)
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return web.Abort(http.StatusNotFound)
	}
	return web.Redirect(fmt.Sprintf("/p/%s/guests/%d", prop.Code, *guest.MergedIntoID)).With("status", "This profile was merged.")
}
