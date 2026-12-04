package unitgroups

import (
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

type GroupForm struct {
	Name string `json:"name"`
}

func (f *GroupForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(80)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[GroupForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := appmiddleware.CurrentProperty(r)
	if _, err := actions.CreateUnitGroup(r, prop, models.CurrentUser(r), form.Name); err != nil {
		if errors.Is(err, actions.ErrUnitGroupNameTaken) {
			return web.Invalid("name", err.Error())
		}
		return web.Fail(err)
	}

	return web.Redirect("/p/"+prop.Code+"/units").With("status", "Unit group created.")
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("group")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[GroupForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := appmiddleware.CurrentProperty(r)
	if _, err := actions.UpdateUnitGroup(r, prop, models.CurrentUser(r), id, form.Name); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, actions.ErrUnitGroupNameTaken) {
			return web.Invalid("name", err.Error())
		}
		return web.Fail(err)
	}

	return web.Redirect("/p/"+prop.Code+"/units").With("status", "Unit group updated.")
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("group")
	if err != nil {
		return web.Fail(err)
	}
	prop := appmiddleware.CurrentProperty(r)
	if err := actions.DeleteUnitGroup(r, prop, models.CurrentUser(r), id); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, actions.ErrUnitGroupHasActiveUnits) {
			return web.Invalid("group", err.Error())
		}
		return web.Fail(err)
	}

	return web.Redirect("/p/"+prop.Code+"/units").With("status", "Unit group deleted.")
}
