package adminpropertygroups

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/access"
	"app/models"
)

type StoreGroup struct {
	Name string `json:"name"`
}

func (f *StoreGroup) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(120)))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreGroup]()
	if err != nil {
		return web.Fail(err)
	}

	group, err := access.CreatePropertyGroup(r, models.CurrentUser(r), form.Name)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Property group %s created.", group.Name))
	return web.RedirectRoute("admin.properties.index")
}
