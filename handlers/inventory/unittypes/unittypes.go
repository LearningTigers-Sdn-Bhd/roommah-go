package unittypes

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
	"app/actions/ledger"
	"app/features"
	"app/guards"
	"app/models"
)

type UnitTypeForm struct {
	Name            string          `json:"name"`
	SellUnit        models.SellUnit `json:"sell_unit"`
	Description     *string         `json:"description"`
	MaxAdults       int             `json:"max_adults"`
	MaxChildren     int             `json:"max_children"`
	BaseOccupancy   int             `json:"base_occupancy"`
	SmokingAllowed  bool            `json:"smoking_allowed"`
	PetsAllowed     bool            `json:"pets_allowed"`
	PrintLabel      *string         `json:"print_label"`
	TermsDocumentID *int64          `json:"terms_document_id"`
}

func (f *UnitTypeForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.MaxAdults, rule.Min(1)),
		rule.Field(&f.BaseOccupancy, rule.Min(1)),
	)
}

func Index(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	types, err := model.Query[models.UnitType]().WhereEq("property_id", prop.ID).OrderBy("position").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	bedsEnabled, _ := feature.For(prop).Active(r, features.BedRoomTypes)
	termsDocs, _ := ledger.ListTermsDocuments(r, prop.ID, models.TermsKindRegistration)
	return inertia.Render("Units/Types", inertia.Props{
		"unitTypes":      types,
		"canManage":      guards.HasPermission(r, models.PermUnitsManage),
		"bedsEnabled":    bedsEnabled,
		"sellUnits":      models.SellUnitOptions(),
		"termsDocuments": termsDocs,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[UnitTypeForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	_, err = inventory.CreateUnitType(r, prop, models.CurrentUser(r), toInput(form))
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
	prop := guards.CurrentProperty(r)
	_, err = inventory.UpdateUnitType(r, prop, models.CurrentUser(r), id, toInput(form))
	if err != nil {
		return handleErr(err)
	}

	return web.Redirect("/p/"+prop.Code+"/unit-types").With("status", "Unit type updated.")
}

func toInput(form UnitTypeForm) inventory.UnitTypeInput {
	return inventory.UnitTypeInput{
		Name:            form.Name,
		SellUnit:        form.SellUnit,
		Description:     form.Description,
		MaxAdults:       form.MaxAdults,
		MaxChildren:     form.MaxChildren,
		BaseOccupancy:   form.BaseOccupancy,
		SmokingAllowed:  form.SmokingAllowed,
		PetsAllowed:     form.PetsAllowed,
		PrintLabel:      form.PrintLabel,
		TermsDocumentID: form.TermsDocumentID,
	}
}

func handleErr(err error) *web.Response {
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if errors.Is(err, inventory.ErrUnitTypeNameTaken) || errors.Is(err, inventory.ErrUnitTypeArchived) {
		return web.Invalid("name", err.Error())
	}
	if errors.Is(err, inventory.ErrBedFeatureInactive) || errors.Is(err, inventory.ErrSellUnitInvalid) || errors.Is(err, inventory.ErrSellUnitImmutable) {
		return web.Invalid("sell_unit", err.Error())
	}
	if errors.Is(err, inventory.ErrTermsDocumentInvalid) {
		return web.Invalid("terms_document_id", err.Error())
	}
	return web.Fail(err)
}
