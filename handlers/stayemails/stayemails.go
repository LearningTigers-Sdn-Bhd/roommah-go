package stayemails

import (
	"errors"
	"net/http"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

type SendEmailForm struct {
	Kind models.GuestEmailKind `json:"kind"`
}

func (f *SendEmailForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Kind, rule.Required),
	)
}

func Store(r *web.Request) *web.Response {
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[SendEmailForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := appmiddleware.CurrentProperty(r)

	_, err = actions.QueueGuestEmail(r, prop, models.CurrentUser(r), stayID, form.Kind, actions.GuestEmailOptions{})
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, actions.ErrGuestHasNoEmail) || errors.Is(err, actions.ErrGuestEmailInvalid) {
			return web.Invalid("kind", err.Error())
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", form.Kind.Label()+" email queued.")
	return web.Redirect("/p/" + prop.Code + "/stays/" + strconv.FormatInt(stayID, 10))
}
