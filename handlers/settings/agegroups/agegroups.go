package agegroups

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/core"
	"app/guards"
	"app/models"
)

type updateForm struct {
	Groups []core.AgeGroupInput `json:"groups"`
}

func Edit(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	if err := core.SeedPropertyAgeGroups(r, prop.ID); err != nil {
		return web.Fail(err)
	}
	rows, err := core.PropertyAgeGroups(r, prop.ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Settings/AgeGroups", inertia.Props{"code": prop.Code, "groups": rows})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Bind[updateForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	err = core.SaveAgeGroups(r, prop.ID, models.CurrentUser(r), form.Groups)
	if errors.Is(err, core.ErrInvalidAgeGroups) {
		return web.Invalid("groups", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/p/" + prop.Code + "/settings/age-groups")
}
