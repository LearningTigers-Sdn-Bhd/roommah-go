package accountingmappings

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/accounting"
	"app/guards"
	"app/handlers/settings/accountingconnections"
	"app/models"
)

type mappingForm struct {
	Mappings map[string]string `json:"mappings"`
}

func (f *mappingForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Mappings, rule.Required))
}

func Index(r *web.Request) *web.Response {
	p := guards.CurrentProperty(r)
	codes, err := model.Query[models.TransactionCode]().WhereEq("property_id", p.ID).OrderBy("kind").OrderBy("code").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	connection, err := accounting.Connection(r, p.ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Accounting/Accounts", inertia.Props{
		"codes": codes, "setupStatus": connection.SetupStatus(), "base": accountingconnections.Path(p),
	})
}

func Update(r *web.Request) *web.Response {
	p := guards.CurrentProperty(r)
	form, err := r.Validate[mappingForm]()
	if err != nil {
		return web.Fail(err)
	}
	err = accounting.SaveMappings(r, p.ID, models.CurrentUser(r), form.Mappings)
	if errors.Is(err, accounting.ErrMapping) {
		return web.Invalid("mappings", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Account mappings saved.")
	return web.Redirect(accountingconnections.Path(p) + "/accounts")
}
