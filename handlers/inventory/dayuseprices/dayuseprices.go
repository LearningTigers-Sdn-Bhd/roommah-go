package dayuseprices

import (
	"errors"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/inventory"
	"app/guards"
	"app/models"
)

type PriceForm struct {
	UnitTypeID int64            `json:"unit_type_id"`
	From       date.Date        `json:"from"`
	Until      date.Date        `json:"until"`
	Hours      int              `json:"hours"`
	Amount     *numeric.Decimal `json:"amount"`
	StopSell   bool             `json:"stop_sell"`
}

func (f *PriceForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.UnitTypeID, rule.Required), rule.Field(&f.From, rule.Required),
		rule.Field(&f.Until, rule.Required), rule.Field(&f.Hours, rule.Required), rule.Field(&f.Amount, rule.Required))
}

func Update(r *web.Request) *web.Response {
	planID, err := r.PathInt("plan")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[PriceForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	err = inventory.SaveHourPrice(r, prop, models.CurrentUser(r), planID, inventory.HourPriceInput{
		UnitTypeID: form.UnitTypeID, From: form.From, Until: form.Until, Hours: form.Hours, Amount: *form.Amount, StopSell: form.StopSell,
	})
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, inventory.ErrRateRangeInvalid):
		return web.Invalid("until", err.Error())
	case errors.Is(err, inventory.ErrDayUseWindow):
		return web.Invalid("hours", err.Error())
	case errors.Is(err, inventory.ErrRateUnitTypeNotLinked):
		return web.Invalid("unit_type_id", err.Error())
	case errors.Is(err, inventory.ErrDayUseAmount), errors.Is(err, inventory.ErrDayUsePlan):
		return web.Invalid("amount", err.Error())
	case err != nil:
		return web.Fail(err)
	}
	return web.Redirect("/p/"+prop.Code+"/rates/plans").With("status", "Day-use price saved.")
}
