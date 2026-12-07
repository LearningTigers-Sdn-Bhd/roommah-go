package cataloguecodes

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/access"
	"app/guards"
	"app/models"
)

type codeForm struct {
	Code string `json:"code"`
}

func (f *codeForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Code, rule.Required, rule.Max(20)))
}

func Update(r *web.Request) *web.Response {
	property := guards.CurrentProperty(r)
	id, err := r.PathInt("item")
	if err != nil || id <= 0 {
		return web.Abort(404)
	}
	form, err := r.Validate[codeForm]()
	if err != nil {
		return web.Fail(err)
	}
	err = access.RenameCatalogueCode(r, property.ID, models.CurrentUser(r), r.PathValue("catalogue"), id, form.Code)
	if errors.Is(err, access.ErrTransactionCodeFormat) || errors.Is(err, access.ErrDuplicateCode) {
		return web.Invalid("code", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Code saved.")
	return web.Redirect("/p/" + property.Code + "/settings/catalogues")
}
