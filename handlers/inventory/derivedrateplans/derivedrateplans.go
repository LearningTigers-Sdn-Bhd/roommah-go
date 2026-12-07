package derivedrateplans

import (
	"errors"

	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/inventory"
	"app/guards"
	"app/models"
)

type followerForm struct {
	Name        string                `json:"name"`
	UnitTypeIDs []int64               `json:"unit_type_ids"`
	Kind        models.RateDerivation `json:"derivation"`
	Value       *numeric.Decimal      `json:"derivation_value"`
}

func (f *followerForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(100)), rule.Field(&f.UnitTypeIDs, rule.Required))
}

func Store(r *web.Request) *web.Response {
	parent, err := r.PathInt("plan")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[followerForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	_, err = inventory.CreateDerivedRatePlan(r, prop, models.CurrentUser(r), parent, form.Name, form.UnitTypeIDs,
		inventory.RateAdjustment{Kind: form.Kind, Value: form.Value})
	switch {
	case errors.Is(err, inventory.ErrDerivedRateNameTaken):
		return web.Invalid("name", err.Error())
	case errors.Is(err, inventory.ErrRateParentInvalid), errors.Is(err, inventory.ErrUnitTypeInactiveForNew):
		return web.Invalid("unit_type_ids", err.Error())
	case errors.Is(err, inventory.ErrRateDerivationInvalid):
		return web.Invalid("derivation_value", err.Error())
	case err != nil:
		return web.Fail(err)
	}
	return web.Redirect("/p/"+prop.Code+"/rates/plans").With("status", "Derived rate plan created.")
}

func UnitTypeOptions(r *web.Request, propID int64, plans []models.RatePlan) (map[int64][]int64, error) {
	result := make(map[int64][]int64)
	for _, plan := range plans {
		if plan.IsArchived() || plan.ParentRatePlanID != nil || plan.PropertyID != propID {
			continue
		}
		ids, err := inventory.RatePlanUnitTypeIDs(r, plan)
		if err != nil {
			return nil, err
		}
		active, err := model.Query[models.UnitType]().WhereEq("property_id", propID).WhereIn("id", ids).WhereNull("archived_at").Get(r)
		if err != nil {
			return nil, err
		}
		for _, unit := range active {
			result[plan.ID] = append(result[plan.ID], unit.ID)
		}
	}
	return result, nil
}
