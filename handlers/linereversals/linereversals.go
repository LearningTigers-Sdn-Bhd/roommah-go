package linereversals

import (
	"errors"
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}
	lineID, err := r.PathInt("line")
	if err != nil {
		return web.Fail(err)
	}

	if _, err := ledger.ReverseFolioLine(r, prop, models.CurrentUser(r), stayID, lineID); err != nil {
		switch {
		case errors.Is(err, ledger.ErrFolioNotOpen),
			errors.Is(err, ledger.ErrLineIsChild),
			errors.Is(err, ledger.ErrAlreadyReversed),
			errors.Is(err, ledger.ErrLineIsReversal),
			errors.Is(err, ledger.ErrPaymentLine),
			errors.Is(err, ledger.ErrBusinessDateClosed),
			errors.Is(err, ledger.ErrBusinessDateAuditing):
			return web.Invalid("line", err.Error())
		default:
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "toast", "Folio line reversed.")
	return web.Redirect(fmt.Sprintf("/p/%s/stays/%d/folio", prop.Code, stayID))
}
