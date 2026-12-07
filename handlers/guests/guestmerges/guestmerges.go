package guestmerges

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/models"
)

type mergeForm struct {
	DuplicateID int64 `json:"duplicate_id"`
}

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("guest")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[mergeForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	err = ledger.MergeGuests(r, prop, models.CurrentUser(r), id, form.DuplicateID)
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, ledger.ErrGuestMerge):
		return web.Invalid("duplicate_id", err.Error())
	case err != nil:
		return web.Fail(err)
	default:
		return web.Redirect(fmt.Sprintf("/p/%s/guests/%d", prop.Code, id)).With("status", "Guest profiles merged.")
	}
}
