package twofactorchallenges

import (
	"strconv"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/actions/access"
	"app/models"
)

const (
	SessionUserKey     = "login.2fa.id"
	SessionRememberKey = "login.2fa.remember"
)

type ChallengeForm struct {
	Code         string `json:"code"`
	RecoveryCode string `json:"recovery_code"`
}

func (f *ChallengeForm) Rules() validation.Rules {
	return validation.For(f)
}

func Create(r *web.Request) *web.Response {
	if pendingUser(r) == nil {
		return web.RedirectRoute("login")
	}

	return inertia.Render("Auth/TwoFactorChallenge")
}

func Store(r *web.Request) *web.Response {
	user := pendingUser(r)
	if user == nil {
		return web.RedirectRoute("login")
	}

	form, err := r.Validate[ChallengeForm]()
	if err != nil {
		return web.Fail(err)
	}

	throttleKey := "two-factor:" + strconv.FormatInt(user.ID, 10)
	limit := rate.PerMinute(5)
	if _, err := rate.Check(r, throttleKey, limit); err != nil {
		if logErr := access.RecordSignIn(r, user, models.SignInLockedOut); logErr != nil {
			return web.Fail(logErr)
		}
		return web.Fail(err)
	}

	verified, field, err := verifyChallenge(r, user, form)
	if err != nil {
		return web.Fail(err)
	}
	if !verified {
		_ = rate.Hit(r, throttleKey, limit)
		if err := access.RecordSignIn(r, user, models.SignInTwoFactorFailed); err != nil {
			return web.Fail(err)
		}
		if field == "recovery_code" {
			return web.Invalid("recovery_code", "The provided two-factor recovery code was invalid.")
		}
		return web.Invalid("code", "The provided two-factor authentication code was invalid.")
	}

	remember, _ := r.Session().Value[bool](SessionRememberKey)
	r.Session().Forget(SessionUserKey, SessionRememberKey)
	_ = rate.Clear(r, throttleKey)

	if err := auth.Login(r, user, remember); err != nil {
		return web.Fail(err)
	}

	return access.RedirectAfterWebSignIn(r, user)
}

func verifyChallenge(r *web.Request, user *models.User, form ChallengeForm) (bool, string, error) {
	if !user.IsActive() {
		return false, "code", nil
	}

	if strings.TrimSpace(form.RecoveryCode) != "" {
		ok, err := access.ConsumeRecoveryCode(r, user, form.RecoveryCode)
		return ok, "recovery_code", err
	}

	ok, err := access.VerifyTwoFactorCode(r, user, form.Code)
	return ok, "code", err
}

func pendingUser(r *web.Request) *models.User {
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
