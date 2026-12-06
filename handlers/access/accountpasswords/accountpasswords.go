package accountpasswords

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/access"
	"app/models"
)

type ChangePassword struct {
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
}

func (f *ChangePassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Required, auth.CurrentPassword),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func Edit(r *web.Request) *web.Response {
	return inertia.Render("Account/Password", inertia.Props{
		"updateUrl": "/account/password",
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[ChangePassword]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}
	if user := models.CurrentUser(r); user != nil && user.MustChangePassword {
		if _, err := db.Exec(r, "update users set must_change_password=false,temporary_password_expires_at=null where id=?", user.ID); err != nil {
			return web.Fail(err)
		}
		if user.TemporaryPasswordExpiresAt != nil {
			user.TemporaryPasswordExpiresAt, user.MustChangePassword = nil, false
			return access.RedirectAfterLogin(r, user)
		}
	}

	inertia.Flash(r, "toast", "Your password has been updated.")
	return web.RedirectRoute("account.password.edit")
}
