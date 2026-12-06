package deviceverifications

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/access"
	"app/models"
)

const (
	SessionUserKey     = "login.device.id"
	SessionRememberKey = "login.device.remember"
)

type VerifyDeviceForm struct {
	Code string `json:"code"`
}

func (f *VerifyDeviceForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required),
	)
}

func Create(r *web.Request) *web.Response {
	user := PendingUser(r)
	if user == nil {
		return web.RedirectRoute("login")
	}

	wait, err := access.SecondsUntilNewDeviceResend(r, user)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Auth/VerifyDevice", inertia.Props{
		"email":           access.MaskEmail(user.Email),
		"resendInSeconds": wait,
	})
}

func Store(r *web.Request) *web.Response {
	user := PendingUser(r)
	if user == nil {
		return web.RedirectRoute("login")
	}

	form, err := r.Validate[VerifyDeviceForm]()
	if err != nil {
		return web.Fail(err)
	}

	remember, _ := r.Session().Value[bool](SessionRememberKey)
	deviceCookie, ok, err := access.ConfirmNewDeviceSignIn(r, user, form.Code, remember)
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		if err := access.RecordSignIn(r, user, models.SignInTwoFactorFailed); err != nil {
			return web.Fail(err)
		}
		return web.Invalid("code", "This code is wrong or has expired. Check the latest email or send a new code.")
	}

	r.Session().Forget(SessionUserKey, SessionRememberKey)

	return access.RedirectAfterWebSignIn(r, user).WithCookie(deviceCookie)
}

func PendingUser(r *web.Request) *models.User {
	id, ok := r.Session().Value[int64](SessionUserKey)
	if !ok || id <= 0 {
		return nil
	}
	if access.PendingLoginExpired(r) {
		r.Session().Forget(SessionUserKey, SessionRememberKey)
		return nil
	}

	user, err := model.Find[models.User](r, id)
	if err != nil {
		return nil
	}

	return &user
}
