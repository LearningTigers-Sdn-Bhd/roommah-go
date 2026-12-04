package rateplans

import (
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

type RatePlanForm struct {
	Name             string              `json:"name"`
	Description      *string             `json:"description"`
	PricingBasis     models.PricingBasis `json:"pricing_basis"`
	NightlyRate      numeric.Decimal     `json:"nightly_rate"`
	ExtraAdultAmount numeric.Decimal     `json:"extra_adult_amount"`
	ExtraChildAmount numeric.Decimal     `json:"extra_child_amount"`
	SingleSupplement numeric.Decimal     `json:"single_supplement"`
	IsComplimentary  bool                `json:"is_complimentary"`
	UnitTypeIDs      []int64             `json:"unit_type_ids"`
}

func (f *RatePlanForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
	)
}

func Index(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	plans, err := model.Query[models.RatePlan]().WhereEq("property_id", prop.ID).OrderBy("position").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	types, err := model.Query[models.UnitType]().WhereEq("property_id", prop.ID).WhereNull("archived_at").OrderBy("position").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Rates/Plans", inertia.Props{
		"plans":     plans,
		"unitTypes": types,
		"canManage": appmiddleware.HasPermission(r, models.PermRatesManage),
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[RatePlanForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := appmiddleware.CurrentProperty(r)
	_, err = actions.CreateRatePlan(r, prop, models.CurrentUser(r), toRatePlanInput(form))
	if err != nil {
		return ratePlanErr(err)
	}

	return web.Redirect("/p/"+prop.Code+"/rates/plans").With("status", "Rate plan created.")
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("plan")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[RatePlanForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := appmiddleware.CurrentProperty(r)
	_, err = actions.UpdateRatePlan(r, prop, models.CurrentUser(r), id, toRatePlanInput(form))
	if err != nil {
		return ratePlanErr(err)
	}

	return web.Redirect("/p/"+prop.Code+"/rates/plans").With("status", "Rate plan updated.")
}

func toRatePlanInput(form RatePlanForm) actions.RatePlanInput {
	return actions.RatePlanInput{
		Name:             form.Name,
		Description:      form.Description,
		PricingBasis:     form.PricingBasis,
		NightlyRate:      form.NightlyRate,
		ExtraAdultAmount: form.ExtraAdultAmount,
		ExtraChildAmount: form.ExtraChildAmount,
		SingleSupplement: form.SingleSupplement,
		IsComplimentary:  form.IsComplimentary,
		UnitTypeIDs:      form.UnitTypeIDs,
	}
}

func ratePlanErr(err error) *web.Response {
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	switch {
	case errors.Is(err, actions.ErrRatePlanPricingInvalid):
		return web.Invalid("pricing_basis", err.Error())
	case errors.Is(err, actions.ErrUnitTypeInactiveForNew):
		return web.Invalid("unit_type_ids", err.Error())
	case errors.Is(err, actions.ErrRatePlanArchived):
		return web.Invalid("name", err.Error())
	default:
		return web.Fail(err)
	}
}
