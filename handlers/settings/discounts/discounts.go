package discounts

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

type discountForm access.DiscountInput

func (f *discountForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Code, rule.Required),
		rule.Field(&f.Type, rule.Required, rule.In("percent", "fixed", "open")),
		rule.Field(&f.Scope, rule.Required, rule.In("unit_only", "all_charges", "selected")),
	)
}

func Store(r *web.Request) *web.Response {
	return save(r, 0)
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("discount")
	if err != nil || id <= 0 {
		return web.Abort(404)
	}
	return save(r, id)
}

func save(r *web.Request, id int64) *web.Response {
	prop := guards.CurrentProperty(r)
	form, err := r.Validate[discountForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := access.SaveDiscount(r, prop.ID, models.CurrentUser(r), id, access.DiscountInput(form)); err != nil {
		return discountError(err)
	}
	inertia.Flash(r, "toast", "Discount saved.")
	return web.Redirect("/p/" + prop.Code + "/settings/discounts")
}

func discountError(err error) *web.Response {
	switch {
	case errors.Is(err, access.ErrDiscountName):
		return web.Invalid("name", err.Error())
	case errors.Is(err, access.ErrDiscountCode), errors.Is(err, access.ErrDuplicateCode):
		return web.Invalid("code", err.Error())
	case errors.Is(err, access.ErrDiscountValue):
		return web.Invalid("value", err.Error())
	case errors.Is(err, access.ErrDiscountTargets):
		return web.Invalid("transaction_code_ids", err.Error())
	default:
		return web.Fail(err)
	}
}
