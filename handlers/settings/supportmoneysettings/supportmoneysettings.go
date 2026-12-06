package supportmoneysettings

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/core"
	"app/guards"
	"app/models"
)

type input struct {
	Allowed *bool `json:"allowed"`
}

func (f *input) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Allowed, rule.Required))
}

func Update(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	form, err := r.Validate[input]()
	if err != nil {
		return web.Fail(err)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := core.SeedPropertySettings(ctx, prop); err != nil {
			return err
		}
		res, err := db.Exec(ctx, "update property_settings set allow_support_money_corrections=? where property_id=? and allow_support_money_corrections <> ?", *form.Allowed, prop.ID, *form.Allowed)
		if err != nil {
			return err
		}
		if count, _ := res.RowsAffected(); count == 0 {
			return nil
		}
		return core.LogActivity(ctx, &prop.ID, models.CurrentUser(r), "property.support-money-updated", "property", prop.ID, map[string]any{"allowed": *form.Allowed})
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/p/" + prop.Code + "/settings/property")
}
