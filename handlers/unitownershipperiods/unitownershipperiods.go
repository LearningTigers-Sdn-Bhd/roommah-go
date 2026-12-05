package unitownershipperiods

import (
	"errors"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

type ShareItemForm struct {
	UnitOwnerID  int64           `json:"unit_owner_id"`
	SharePercent numeric.Decimal `json:"share_percent"`
}

type StorePeriodForm struct {
	UnitID               int64           `json:"unit_id"`
	StartsOn             string          `json:"starts_on"`
	EndsOn               *string         `json:"ends_on"`
	ManagementFeePercent numeric.Decimal `json:"management_fee_percent"`
	Shares               []ShareItemForm `json:"shares"`
}

func (f *StorePeriodForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.UnitID, rule.Required, rule.Min(1)),
		rule.Field(&f.StartsOn, rule.Required),
	)
}

type UpdatePeriodForm struct {
	ManagementFeePercent numeric.Decimal `json:"management_fee_percent"`
	Shares               []ShareItemForm `json:"shares"`
}

func (f *UpdatePeriodForm) Rules() validation.Rules {
	return validation.For(f)
}

func Store(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	form, err := r.Validate[StorePeriodForm]()
	if err != nil {
		return web.Fail(err)
	}
	startsOn, err := date.Parse(form.StartsOn)
	if err != nil {
		return web.Invalid("starts_on", "Use YYYY-MM-DD date format.")
	}
	var endsOn *date.Date
	if form.EndsOn != nil && *form.EndsOn != "" {
		parsed, err := date.Parse(*form.EndsOn)
		if err != nil {
			return web.Invalid("ends_on", "Use YYYY-MM-DD date format.")
		}
		endsOn = &parsed
	}

	_, err = actions.CreateUnitOwnershipPeriod(r, prop, models.CurrentUser(r), actions.OwnershipPeriodInput{
		UnitID:               form.UnitID,
		StartsOn:             startsOn,
		EndsOn:               endsOn,
		ManagementFeePercent: form.ManagementFeePercent,
		Shares:               toShareInputs(form.Shares),
	})
	if err != nil {
		return mapPeriodError(err)
	}

	inertia.Flash(r, "toast", "Unit ownership period saved.")
	return web.Redirect("/p/" + prop.Code + "/settings/unit-owners")
}

func Update(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	periodID, err := r.PathInt("period")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[UpdatePeriodForm]()
	if err != nil {
		return web.Fail(err)
	}
	_, err = actions.UpdateUnitOwnershipPeriod(r, prop, models.CurrentUser(r), periodID, form.ManagementFeePercent, toShareInputs(form.Shares))
	if err != nil {
		return mapPeriodError(err)
	}

	inertia.Flash(r, "toast", "Ownership shares updated.")
	return web.Redirect("/p/" + prop.Code + "/settings/unit-owners")
}

func toShareInputs(items []ShareItemForm) []actions.OwnershipShareInput {
	out := make([]actions.OwnershipShareInput, 0, len(items))
	for _, it := range items {
		out = append(out, actions.OwnershipShareInput{UnitOwnerID: it.UnitOwnerID, SharePercent: it.SharePercent})
	}
	return out
}

func mapPeriodError(err error) *web.Response {
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	switch {
	case errors.Is(err, actions.ErrOwnershipSharesRequired),
		errors.Is(err, actions.ErrOwnershipSharesMustTotal100),
		errors.Is(err, actions.ErrOwnershipShareInvalid),
		errors.Is(err, actions.ErrOwnershipDuplicateOwner),
		errors.Is(err, actions.ErrUnitOwnerArchived):
		return web.Invalid("shares", err.Error())
	case errors.Is(err, actions.ErrOwnershipDatesInvalid),
		errors.Is(err, actions.ErrOwnershipDatesOverlap):
		return web.Invalid("starts_on", err.Error())
	case errors.Is(err, actions.ErrPercentOutOfRange):
		return web.Invalid("management_fee_percent", err.Error())
	case errors.Is(err, actions.ErrOwnershipUnitArchived),
		errors.Is(err, actions.ErrOwnershipLockedByStatement):
		return web.Invalid("unit_id", err.Error())
	default:
		return web.Fail(err)
	}
}
