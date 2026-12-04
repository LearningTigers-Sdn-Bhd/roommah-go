package unittypes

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

type UnitTypeForm struct {
	Name           string  `json:"name"`
	Description    *string `json:"description"`
	MaxAdults      int     `json:"max_adults"`
	MaxChildren    int     `json:"max_children"`
	BaseOccupancy  int     `json:"base_occupancy"`
	SmokingAllowed bool    `json:"smoking_allowed"`
	PetsAllowed    bool    `json:"pets_allowed"`
	PrintLabel     *string `json:"print_label"`
}

func (f *UnitTypeForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.MaxAdults, rule.Min(1)),
		rule.Field(&f.BaseOccupancy, rule.Min(1)),
	)
}

func Index(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	types, err := model.Query[models.UnitType]().WhereEq("property_id", prop.ID).OrderBy("position").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Units/Types", inertia.Props{
		"unitTypes": types,
		"canManage": appmiddleware.HasPermission(r, models.PermUnitsManage),
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[UnitTypeForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := appmiddleware.CurrentProperty(r)
	_, err = actions.CreateUnitType(r, prop, models.CurrentUser(r), toInput(form))
	if err != nil {
		return handleErr(err)
	}

	return web.Redirect("/p/"+prop.Code+"/unit-types").With("status", "Unit type created.")
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("unitType")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[UnitTypeForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := appmiddleware.CurrentProperty(r)
	_, err = actions.UpdateUnitType(r, prop, models.CurrentUser(r), id, toInput(form))
	if err != nil {
		return handleErr(err)
	}

	return web.Redirect("/p/"+prop.Code+"/unit-types").With("status", "Unit type updated.")
}

func toInput(form UnitTypeForm) actions.UnitTypeInput {
	return actions.UnitTypeInput{
		Name:           form.Name,
		Description:    form.Description,
		MaxAdults:      form.MaxAdults,
		MaxChildren:    form.MaxChildren,
		BaseOccupancy:  form.BaseOccupancy,
		SmokingAllowed: form.SmokingAllowed,
		PetsAllowed:    form.PetsAllowed,
		PrintLabel:     form.PrintLabel,
	}
}

func handleErr(err error) *web.Response {
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if errors.Is(err, actions.ErrUnitTypeNameTaken) || errors.Is(err, actions.ErrUnitTypeArchived) {
		return web.Invalid("name", err.Error())
	}
	return web.Fail(err)
}
