package goliverequests

import (
	"errors"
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

type Withdrawal struct {
	ReviewID int64 `json:"review_id"`
}

func (f *Withdrawal) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.ReviewID, rule.Required, rule.Min(1)))
}

func Store(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	err := actions.RequestGoLive(r, prop, models.CurrentUser(r))
	if err != nil {
		return requestError(err)
	}
	inertia.Flash(r, "toast", "Go-live request sent for review.")
	return web.Redirect("/p/" + prop.Code + "/onboarding/review")
}

func Destroy(r *web.Request) *web.Response {
	form, err := r.Validate[Withdrawal]()
	if err != nil {
		return web.Fail(err)
	}
	prop := appmiddleware.CurrentProperty(r)
	if err := actions.WithdrawGoLive(r, prop, models.CurrentUser(r), form.ReviewID); err != nil {
		return requestError(err)
	}
	inertia.Flash(r, "toast", "Go-live request withdrawn.")
	return web.Redirect("/p/" + prop.Code + "/onboarding/review")
}

func requestError(err error) *web.Response {
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, actions.ErrGoLiveNotReady), errors.Is(err, actions.ErrGoLiveNotPending), errors.Is(err, actions.ErrGoLiveUnavailable):
		return web.Invalid("review_id", err.Error())
	default:
		return web.Fail(err)
	}
}
