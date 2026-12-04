package sessions

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Auth/Login")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	throttleKey := "login:" + form.Email + "|" + r.IP()
	limit := rate.PerMinute(5)
	if _, err := rate.Check(r, throttleKey, limit); err != nil {
		return web.Fail(err)
	}

	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		_ = rate.Hit(r, throttleKey, limit)
		return web.Invalid("email", "These credentials do not match our records.")
	}
	if !user.IsActive() {
		return web.Invalid("email", "This account has been deactivated.")
	}

	if err := auth.Login(r, user, form.Remember); err != nil {
		return web.Fail(err)
	}
	_ = rate.Clear(r, throttleKey)

	return redirectAfterLogin(r, user)
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)
	return web.RedirectRoute("login")
}

func redirectAfterLogin(r *web.Request, user *models.User) *web.Response {
	if user.IsAdmin {
		return auth.RedirectIntended("/admin/settings")
	}

	if user.LastPropertyID != nil {
		if prop, err := model.Find[models.Property](r, *user.LastPropertyID); err == nil {
			return auth.RedirectIntended("/p/" + prop.Code + "/stays")
		}
	}
	if user.PropertyID != nil {
		if prop, err := model.Find[models.Property](r, *user.PropertyID); err == nil {
			return auth.RedirectIntended("/p/" + prop.Code + "/stays")
		}
	}

	return auth.RedirectIntended("/")
}
