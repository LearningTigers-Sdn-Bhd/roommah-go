package partnerjoins

import (
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/platform"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	code := strings.ToUpper(strings.TrimSpace(r.PathValue("code")))
	partner, err := model.Query[models.Partner]().WhereEq("signup_code", code).WhereEq("status", models.PartnerActive).First(r)
	if db.IsNotFound(err) {
		r.Session().Forget(platform.PartnerSignupSessionKey)
		return web.Redirect("/register").With("status", "This partner signup link is no longer active.")
	}
	if err != nil {
		return web.Fail(err)
	}
	r.Session().Put(platform.PartnerSignupSessionKey, partner.SignupCode)
	return web.Redirect("/register")
}
