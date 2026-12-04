package folioclosures

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}

	folio, err := actions.CloseFolio(r, prop, models.CurrentUser(r), stayID)
	if err != nil {
		switch {
		case db.IsNotFound(err):
			return web.Abort(http.StatusNotFound)
		case errors.Is(err, actions.ErrFolioNotOpen),
			errors.Is(err, actions.ErrBalanceNotZero),
			errors.Is(err, actions.ErrOnlineRefundPending):
			return web.Invalid("folio", err.Error())
		default:
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Folio %s closed.", folio.Number))
	return web.Redirect(fmt.Sprintf("/p/%s/stays/%d/folio", prop.Code, stayID))
}

func Destroy(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}

	folio, err := actions.ReopenFolio(r, prop, models.CurrentUser(r), stayID)
	if err != nil {
		switch {
		case db.IsNotFound(err):
			return web.Abort(http.StatusNotFound)
		case errors.Is(err, actions.ErrFolioNotClosed):
			return web.Invalid("folio", err.Error())
		default:
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Folio %s reopened.", folio.Number))
	return web.Redirect(fmt.Sprintf("/p/%s/stays/%d/folio", prop.Code, stayID))
}
