package middleware

import (
	"net/http"

	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type RequireSupportTwoFactor struct{}

func (RequireSupportTwoFactor) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if !SupportTwoFactorMissing(r, user) {
		return next(r)
	}

	const message = "Two-factor required for this action."
	if r.ExpectsJSON() {
		return web.JSON(map[string]string{"message": message}).WithStatus(http.StatusForbidden)
	}

	res := web.Back()
	if r.Header.Get("Referer") == "" && r.Session().PreviousURL() == "" {
		res = web.Redirect("/admin/settings")
	}

	return res.With("toast", map[string]string{
		"type":    "error",
		"message": message,
	})
}

func SupportTwoFactorMissing(r *web.Request, user *models.User) bool {
	if user == nil || !user.IsAdmin || user.HasConfirmedTwoFactor() {
		return false
	}

	return services.From(r).SupportRequireTwoFactor
}

func SupportTwoFactorProp(r *web.Request, user *models.User) map[string]bool {
	if user == nil || !user.IsAdmin || user.HasConfirmedTwoFactor() {
		return nil
	}

	return map[string]bool{"required": services.From(r).SupportRequireTwoFactor}
}
