package invitations

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/access"
	"app/models"
)

type AcceptInvitation struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}

func (f *AcceptInvitation) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(200)),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password),
	)
}

func Show(r *web.Request) *web.Response {
	token := r.PathValue("token")
	inv, ok, err := access.LookupOpenInvitation(r, token)
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		return inertia.Render("Auth/AcceptInvitation", inertia.Props{"valid": false})
	}

	return inertia.Render("Auth/AcceptInvitation", inertia.Props{
		"valid":     true,
		"email":     inv.Email,
		"name":      inv.Name,
		"acceptUrl": "/invitations/" + token,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[AcceptInvitation]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := access.AcceptStaffInvitation(r, r.PathValue("token"), form.Name, form.Password)
	if err != nil {
		if errors.Is(err, access.ErrInvitationInvalid) {
			return web.Invalid("token", err.Error())
		}
		return web.Fail(err)
	}

	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}
	if user.PropertyID != nil {
		if prop, err := model.Find[models.Property](r, *user.PropertyID); err == nil {
			return web.Redirect(access.PropertyLandingPath(r, &prop, &user))
		}
	}

	return web.Redirect("/")
}
