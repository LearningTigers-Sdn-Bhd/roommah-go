package units

import (
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/inventory"
	"app/features"
	"app/guards"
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
	prop := guards.CurrentProperty(r)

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

	beds, err := inventory.PropertyBeds(r, prop.ID)
	if err != nil {
		return web.Fail(err)
	}
	bedPrefixes, err := inventory.PropertyBedPrefixes(r, prop.ID)
	if err != nil {
		return web.Fail(err)
	}
	bedsEnabled, _ := feature.For(prop).Active(r, features.BedRoomTypes)

	return inertia.Render("Units/Index", inertia.Props{
		"units":       items,
		"unitTypes":   types,
		"groups":      groups,
		"beds":        beds,
		"bedPrefixes": bedPrefixes,
		"bedLimit":    inventory.MaxGeneratedBeds,
		"bedsEnabled": bedsEnabled,
		"baseUrl":     "/p/" + prop.Code,
		"canManage":   guards.HasPermission(r, models.PermUnitsManage),
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[UnitForm]()
	if err != nil {
		return web.Fail(err)
	}

	prop := guards.CurrentProperty(r)
	_, err = inventory.CreateUnit(r, prop, models.CurrentUser(r), inventory.UnitInput{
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

	prop := guards.CurrentProperty(r)
	_, err = inventory.UpdateUnit(r, prop, models.CurrentUser(r), unitID, inventory.UnitInput{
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
	case errors.Is(err, inventory.ErrUnitNameTaken):
		return web.Invalid("name", err.Error())
	case errors.Is(err, inventory.ErrUnitHasAssignedFuture),
		errors.Is(err, inventory.ErrUnitTypeInactiveForNew),
		errors.Is(err, inventory.ErrUnitArchivedReadOnly),
		errors.Is(err, inventory.ErrUnitHasBedsCannotSellUnit):
		return web.Invalid("unit_type_id", err.Error())
	default:
		return web.Fail(err)
	}
}
