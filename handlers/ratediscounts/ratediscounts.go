package ratediscounts

import (
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/actions/inventory"
	"app/guards"
	"app/models"
)

type DiscountRow struct {
	MinNights    int                     `json:"min_nights"`
	DiscountType models.StayDiscountType `json:"discount_type"`
	Value        numeric.Decimal         `json:"value"`
	FromNight    int                     `json:"from_night"`
}

type DiscountsForm struct {
	Discounts []DiscountRow `json:"discounts"`
}

func (f *DiscountsForm) Rules() validation.Rules {
	return validation.For(f)
}

func Update(r *web.Request) *web.Response {
	planID, err := r.PathInt("plan")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[DiscountsForm]()
	if err != nil {
		return web.Fail(err)
	}

	inputs := make([]inventory.StayDiscountInput, len(form.Discounts))
	for i, d := range form.Discounts {
		inputs[i] = inventory.StayDiscountInput{
			MinNights:    d.MinNights,
			DiscountType: d.DiscountType,
			Value:        d.Value,
			FromNight:    d.FromNight,
		}
	}

	prop := guards.CurrentProperty(r)
	if _, err := inventory.SaveStayDiscounts(r, prop, models.CurrentUser(r), planID, inputs); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, inventory.ErrStayDiscountInvalid) || errors.Is(err, inventory.ErrStayDiscountDuplicate) || errors.Is(err, inventory.ErrRatePlanArchived) {
			return web.Invalid("discounts", err.Error())
		}
		return web.Fail(err)
	}

	return web.Redirect("/p/"+prop.Code+"/rates/plans").With("status", "Discounts saved.")
}
