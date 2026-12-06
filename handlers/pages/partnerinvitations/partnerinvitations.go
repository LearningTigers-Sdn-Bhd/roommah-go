package partnerinvitations

import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/platform"
)

type acceptance struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}

func (f *acceptance) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(200)),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func Show(r *web.Request) *web.Response {
	invite, err := platform.OpenPartnerInvitation(r, r.PathValue("token"))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Auth/AcceptPartnerInvitation", inertia.Props{"email": invite.Email}).
		WithHeader("Cache-Control", "private, no-store").WithHeader("Referrer-Policy", "no-referrer")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[acceptance]()
	if err != nil {
		return web.Fail(err)
	}
	user, err := platform.AcceptPartnerInvitation(r, r.PathValue("token"), form.Name, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/partner").WithHeader("Cache-Control", "private, no-store")
}
