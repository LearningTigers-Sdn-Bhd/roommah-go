package foliovoids

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

type StoreVoid struct {
	Reason string `json:"reason"`
}

func (f *StoreVoid) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reason, rule.Required, rule.Max(500)),
	)
}

func Store(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreVoid]()
	if err != nil {
		return web.Fail(err)
	}

	folio, err := actions.VoidFolio(r, prop, models.CurrentUser(r), stayID, form.Reason)
	if err != nil {
		switch {
		case db.IsNotFound(err):
			return web.Abort(http.StatusNotFound)
		case errors.Is(err, actions.ErrVoidReasonRequired),
			errors.Is(err, actions.ErrFolioNotOpen),
			errors.Is(err, actions.ErrBalanceNotZero),
			errors.Is(err, actions.ErrFolioHasPayments),
			errors.Is(err, actions.ErrBusinessDateClosed),
			errors.Is(err, actions.ErrBusinessDateAuditing):
			return web.Invalid("folio", err.Error())
		default:
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Folio %s voided.", folio.Number))
	return web.Redirect(fmt.Sprintf("/p/%s/stays/%d/folio", prop.Code, stayID))
}
