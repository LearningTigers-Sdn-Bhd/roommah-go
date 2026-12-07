package ratederivations

import (
	"errors"
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/actions/core"
	"app/actions/inventory"
	"app/guards"
	"app/models"
)

type derivationForm struct {
	ParentID *int64                `json:"parent_rate_plan_id"`
	Kind     models.RateDerivation `json:"derivation"`
	Value    *numeric.Decimal      `json:"derivation_value"`
	Confirm  bool                  `json:"confirm_clear_prices"`
}

func Edit(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	id, err := r.PathInt("plan")
	if err != nil {
		return web.Fail(err)
	}
	view, err := inventory.RateDerivationOptions(r, prop.ID, id)
	if err != nil {
		return web.Fail(err)
	}
	list := fmt.Sprintf("/p/%s/rates/plans", prop.Code)
	return inertia.Render("Rates/Derivation", inertia.Props{"view": view, "planUrl": fmt.Sprintf("%s/%d", list, id), "listUrl": list, "currency": prop.Currency})
}

func Update(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	id, err := r.PathInt("plan")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[derivationForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := inventory.SetRateDerivation(r, prop, models.CurrentUser(r), id, form.ParentID, form.adjustment(), form.Confirm); err != nil {
		return derivationError(err)
	}
	return web.Redirect(fmt.Sprintf("/p/%s/rates/plans/%d/derivation", prop.Code, id)).With("status", "Rate pricing saved.")
}

func (f derivationForm) adjustment() inventory.RateAdjustment {
	return inventory.RateAdjustment{Kind: f.Kind, Value: f.Value}
}

func Preview(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	id, err := r.PathInt("plan")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[derivationForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.ParentID == nil {
		return web.Invalid("parent_rate_plan_id", "Choose a base plan to preview.")
	}
	rows, err := inventory.PreviewRateDerivation(r, prop.ID, id, *form.ParentID, form.adjustment(), core.PropertyToday(r, prop.ID))
	if err != nil {
		return derivationError(err)
	}
	return web.JSON(rows)
}

func derivationError(err error) *web.Response {
	switch {
	case errors.Is(err, inventory.ErrRateDerivationInvalid):
		return web.Invalid("derivation_value", err.Error())
	case errors.Is(err, inventory.ErrConfirmRateConversion):
		return web.Invalid("confirm_clear_prices", err.Error())
	case errors.Is(err, inventory.ErrRateParentInvalid), errors.Is(err, inventory.ErrRatePlanHasFollowers), errors.Is(err, inventory.ErrRatePlanArchived):
		return web.Invalid("parent_rate_plan_id", err.Error())
	default:
		return web.Fail(err)
	}
}
