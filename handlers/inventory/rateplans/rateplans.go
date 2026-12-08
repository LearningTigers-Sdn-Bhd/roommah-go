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

	"app/actions/inventory"
	"app/guards"
	"app/handlers/inventory/derivedrateplans"
	"app/models"
)

type RatePlanForm struct {
	DayUseMinHours       *int                          `json:"day_use_min_hours"`
	DayUseMaxHours       *int                          `json:"day_use_max_hours"`
	DayUseFrom           string                        `json:"day_use_from"`
	DayUseUntil          string                        `json:"day_use_until"`
	FixedNights          *int                          `json:"fixed_nights"`
	PackageUnit          *models.PackageUnit           `json:"package_unit"`
	ExtraNightRatePlanID *int64                        `json:"extra_night_rate_plan_id"`
	DropOutPricing       *models.PackageDropOutPricing `json:"drop_out_pricing"`
	Name                 string                        `json:"name"`
	Description          *string                       `json:"description"`
	PricingBasis         models.PricingBasis           `json:"pricing_basis"`
	NightlyRate          numeric.Decimal               `json:"nightly_rate"`
	ExtraAdultAmount     numeric.Decimal               `json:"extra_adult_amount"`
	ExtraChildAmount     numeric.Decimal               `json:"extra_child_amount"`
	SingleSupplement     numeric.Decimal               `json:"single_supplement"`
	IsComplimentary      bool                          `json:"is_complimentary"`
	UnitTypeIDs          []int64                       `json:"unit_type_ids"`
}

func (f *RatePlanForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
	)
}

func Index(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	plans, err := model.Query[models.RatePlan]().WhereEq("property_id", prop.ID).OrderBy("position").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	types, err := model.Query[models.UnitType]().WhereEq("property_id", prop.ID).WhereNull("archived_at").OrderBy("position").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	canManage := guards.HasPermission(r, models.PermRatesManage)
	var followerTypes map[int64][]int64
	if canManage {
		followerTypes, err = derivedrateplans.UnitTypeOptions(r, prop.ID, plans)
		if err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Rates/Plans", inertia.Props{
		"plans":              plans,
		"dayUseBasis":        models.EnumOption{Value: string(models.PricingDayUse), Label: models.PricingDayUse.Label()},
		"packageBasis":       models.EnumOption{Value: string(models.PricingPackage), Label: models.PricingPackage.Label()},
		"packageUnitOptions": models.PackageUnitOptions(),
		"dropOutOptions":     models.PackageDropOutPricingOptions(),
		"today":              prop.BusinessDate.String(),
		"unitTypes":          types,
		"canManage":          canManage,
		"followerTypes":      followerTypes,
		"listUrl":            "/p/" + prop.Code + "/rates/plans",
		"currency":           prop.Currency,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[RatePlanForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	_, err = inventory.CreateRatePlan(r, prop, models.CurrentUser(r), toRatePlanInput(form))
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
	prop := guards.CurrentProperty(r)
	_, err = inventory.UpdateRatePlan(r, prop, models.CurrentUser(r), id, toRatePlanInput(form))
	if err != nil {
		return ratePlanErr(err)
	}

	return web.Redirect("/p/"+prop.Code+"/rates/plans").With("status", "Rate plan updated.")
}

func toRatePlanInput(form RatePlanForm) inventory.RatePlanInput {
	return inventory.RatePlanInput{
		DayUse: inventory.DayUseRateSettings{MinHours: form.DayUseMinHours, MaxHours: form.DayUseMaxHours, SoldFrom: form.DayUseFrom, SoldUntil: form.DayUseUntil},
		Package: inventory.PackageRateSettings{
			FixedNights: form.FixedNights, PackageUnit: form.PackageUnit,
			ExtraNightRatePlanID: form.ExtraNightRatePlanID, DropOutPricing: form.DropOutPricing,
		},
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
	case errors.Is(err, inventory.ErrDayUseRateSettings):
		return web.Invalid("day_use_min_hours", err.Error())
	case errors.Is(err, inventory.ErrPackageRateSettings), errors.Is(err, inventory.ErrPackageNightsLocked):
		return web.Invalid("fixed_nights", err.Error())
	case errors.Is(err, inventory.ErrRatePlanPricingInvalid):
		return web.Invalid("pricing_basis", err.Error())
	case errors.Is(err, inventory.ErrUnitTypeInactiveForNew), errors.Is(err, inventory.ErrDayUseBedType):
		return web.Invalid("unit_type_ids", err.Error())
	case errors.Is(err, inventory.ErrRateParentInvalid), errors.Is(err, inventory.ErrRatePlanHasFollowers):
		return web.Invalid("unit_type_ids", err.Error())
	case errors.Is(err, inventory.ErrRatePlanArchived):
		return web.Invalid("name", err.Error())
	default:
		return web.Fail(err)
	}
}
