package unitblockcompletions

import (
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

type EndBlockForm struct {
	HousekeepingStatus models.HousekeepingStatus `json:"housekeeping_status"`
}

func (f *EndBlockForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.HousekeepingStatus, rule.Required),
	)
}

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("block")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[EndBlockForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := appmiddleware.CurrentProperty(r)
	if _, err := actions.EndUnitBlock(r, prop, models.CurrentUser(r), id, form.HousekeepingStatus); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, actions.ErrBlockCannotEnd) || errors.Is(err, actions.ErrBlockEndStatusInvalid) {
			return web.Invalid("housekeeping_status", err.Error())
		}
		return web.Fail(err)
	}

	return web.Redirect("/p/"+prop.Code+"/unit-blocks").With("status", "Unit block ended.")
}
