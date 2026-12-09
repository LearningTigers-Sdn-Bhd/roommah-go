package aicontactlinks

import (
	"errors"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/aiassistant"
	"app/guards"
	"app/models"
)

type linkInput struct {
	GuestID int64 `json:"guest_id"`
}

func (f *linkInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.GuestID, rule.Required, rule.Min(1)))
}

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("contact")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[linkInput]()
	if err != nil {
		return web.Fail(err)
	}
	if err := aiassistant.LinkAIContactToGuest(r, guards.CurrentProperty(r), models.CurrentUser(r), id, form.GuestID); err != nil {
		if errors.Is(err, aiassistant.ErrContactGuestInactive) {
			return web.Invalid("guest_id", err.Error())
		}
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Guest linked.")
	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("contact")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if err := aiassistant.UnlinkAIContact(r, guards.CurrentProperty(r), models.CurrentUser(r), id); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Guest unlinked.")
	return web.Back()
}
