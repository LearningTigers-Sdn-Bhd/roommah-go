package linereversals

import (
	"errors"
	"fmt"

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
	lineID, err := r.PathInt("line")
	if err != nil {
		return web.Fail(err)
	}

	if _, err := actions.ReverseFolioLine(r, prop, models.CurrentUser(r), stayID, lineID); err != nil {
		switch {
		case errors.Is(err, actions.ErrFolioNotOpen),
			errors.Is(err, actions.ErrLineIsChild),
			errors.Is(err, actions.ErrAlreadyReversed),
			errors.Is(err, actions.ErrLineIsReversal),
			errors.Is(err, actions.ErrPaymentLine),
			errors.Is(err, actions.ErrBusinessDateClosed),
			errors.Is(err, actions.ErrBusinessDateAuditing):
			return web.Invalid("line", err.Error())
		default:
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "toast", "Folio line reversed.")
	return web.Redirect(fmt.Sprintf("/p/%s/stays/%d/folio", prop.Code, stayID))
}
