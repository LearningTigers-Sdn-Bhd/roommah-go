package guestblacklists

import (
	"errors"
	"net/http"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/models"
)

type BlacklistForm struct {
	Reason string `json:"reason"`
}

func (f *BlacklistForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reason, rule.Required, rule.Max(500)),
	)
}

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("guest")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[BlacklistForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	if _, err := ledger.BlacklistGuest(r, prop, models.CurrentUser(r), id, form.Reason); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, ledger.ErrBlacklistReasonRequired) || errors.Is(err, ledger.ErrGuestAlreadyBlacklisted) || errors.Is(err, ledger.ErrGuestAnonymized) {
			return web.Invalid("reason", err.Error())
		}
		return web.Fail(err)
	}

	return web.Redirect("/p/" + prop.Code + "/guests/" + strconv.FormatInt(id, 10))
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("guest")
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	if _, err := ledger.UnblacklistGuest(r, prop, models.CurrentUser(r), id); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, ledger.ErrGuestNotBlacklisted) || errors.Is(err, ledger.ErrGuestAnonymized) {
			return web.Invalid("guest", err.Error())
		}
		return web.Fail(err)
	}

	return web.Redirect("/p/" + prop.Code + "/guests/" + strconv.FormatInt(id, 10))
}
