package units

import (
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

type UnitForm struct {
	UnitTypeID  int64  `json:"unit_type_id"`
	UnitGroupID *int64 `json:"unit_group_id"`
	Name        string `json:"name"`
}

func (f *UnitForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.UnitTypeID, rule.Required),
		rule.Field(&f.Name, rule.Required, rule.Max(30)),
	)
}

func Index(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)

	items, err := model.Query[models.Unit]().
		WhereEq("property_id", prop.ID).
		OrderBy("position").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	types, err := model.Query[models.UnitType]().WhereEq("property_id", prop.ID).OrderBy("position").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	groups, err := model.Query[models.UnitGroup]().WhereEq("property_id", prop.ID).OrderBy("position").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Units/Index", inertia.Props{
		"units":     items,
		"unitTypes": types,
		"groups":    groups,
		"canManage": appmiddleware.HasPermission(r, models.PermUnitsManage),
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[UnitForm]()
	if err != nil {
		return web.Fail(err)
	}

	prop := appmiddleware.CurrentProperty(r)
	_, err = actions.CreateUnit(r, prop, models.CurrentUser(r), actions.UnitInput{
		UnitTypeID:  form.UnitTypeID,
		UnitGroupID: form.UnitGroupID,
		Name:        form.Name,
	})
	if err != nil {
		return unitError(err)
	}

	return web.Redirect("/p/"+prop.Code+"/units").With("status", "Unit created.")
}

func Update(r *web.Request) *web.Response {
	unitID, err := r.PathInt("unit")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[UnitForm]()
	if err != nil {
		return web.Fail(err)
	}

	prop := appmiddleware.CurrentProperty(r)
	_, err = actions.UpdateUnit(r, prop, models.CurrentUser(r), unitID, actions.UnitInput{
		UnitTypeID:  form.UnitTypeID,
		UnitGroupID: form.UnitGroupID,
		Name:        form.Name,
	})
	if err != nil {
		return unitError(err)
	}

	return web.Redirect("/p/"+prop.Code+"/units").With("status", "Unit updated.")
}

func unitError(err error) *web.Response {
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	switch {
	case errors.Is(err, actions.ErrUnitNameTaken):
		return web.Invalid("name", err.Error())
	case errors.Is(err, actions.ErrUnitHasAssignedFuture),
		errors.Is(err, actions.ErrUnitTypeInactiveForNew),
		errors.Is(err, actions.ErrUnitArchivedReadOnly):
		return web.Invalid("unit_type_id", err.Error())
	default:
		return web.Fail(err)
	}
}
