package sessions

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/access"
	"app/guards"
	"app/handlers/access/deviceverifications"
	"app/handlers/access/twofactorchallenges"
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
		if logErr := access.RecordSignInByEmail(r, form.Email, models.SignInLockedOut); logErr != nil {
			return web.Fail(logErr)
		}
		return web.Fail(err)
	}

	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		_ = rate.Hit(r, throttleKey, limit)
		if err := access.RecordSignInByEmail(r, form.Email, models.SignInFailed); err != nil {
			return web.Fail(err)
		}
		return web.Invalid("email", "These credentials do not match our records.")
	}
	if !user.IsActive() {
		if err := access.RecordSignIn(r, user, models.SignInFailed); err != nil {
			return web.Fail(err)
		}
		return web.Invalid("email", "This account has been deactivated.")
	}

	_ = rate.Clear(r, throttleKey)
	if user.MustChangePassword && user.TemporaryPasswordExpiresAt != nil {
		return signInWithTemporaryPassword(r, user)
	}
	return completeSignIn(r, user, form.Remember)
}

func signInWithTemporaryPassword(r *web.Request, user *models.User) *web.Response {
	if !user.TemporaryPasswordExpiresAt.After(date.Now(r)) {
		if err := access.RecordSignIn(r, user, models.SignInFailed); err != nil {
			return web.Fail(err)
		}
		return web.Invalid("email", "This temporary password has expired. Ask the person who issued it for a new one.")
	}
	if err := auth.Login(r, user, false); err != nil {
		return web.Fail(err)
	}
	return access.RedirectAfterWebSignIn(r, user)
}

func Destroy(r *web.Request) *web.Response {
	if err := guards.RecordSignOut(r); err != nil {
		return web.Fail(err)
	}
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)
	return web.RedirectRoute("login")
}

func completeSignIn(r *web.Request, user *models.User, remember bool) *web.Response {
	if user.HasConfirmedTwoFactor() {
		r.Session().Put(twofactorchallenges.SessionUserKey, user.ID)
		r.Session().Put(twofactorchallenges.SessionRememberKey, remember)
		access.MarkPendingLogin(r)
		return web.RedirectRoute("two-factor.login")
	}

	if access.RequiresNewDeviceCheck(r, user) {
		return handleNewDeviceCheck(r, user, remember)
	}

	if err := auth.Login(r, user, remember); err != nil {
		return web.Fail(err)
	}

	return access.RedirectAfterWebSignIn(r, user)
}

func handleNewDeviceCheck(r *web.Request, user *models.User, remember bool) *web.Response {
	trusted, err := access.FindTrustedDevice(r, user)
	if err != nil {
		return web.Fail(err)
	}

	if trusted != nil {
		deviceCookie, err := access.TrustDevice(r, user, trusted)
		if err != nil {
			return web.Fail(err)
		}
		if err := auth.Login(r, user, remember); err != nil {
			return web.Fail(err)
		}
		return access.RedirectAfterWebSignIn(r, user).WithCookie(deviceCookie)
	}

	if _, err := access.SendNewDeviceCode(r, user); err != nil {
		return web.Fail(err)
	}

	r.Session().Put(deviceverifications.SessionUserKey, user.ID)
	r.Session().Put(deviceverifications.SessionRememberKey, remember)
	access.MarkPendingLogin(r)
	return web.RedirectRoute("login.otp.show")
}
