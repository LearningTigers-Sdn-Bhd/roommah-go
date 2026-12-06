package staytimelines

import (
	"errors"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/inventory"
	"app/actions/ledger"
	"app/actions/operations"
	"app/guards"
	"app/models"
)

type UpdateForm struct {
	UnitID                    int64     `json:"unit_id"`
	ArrivalDate               date.Date `json:"arrival_date"`
	DepartureDate             date.Date `json:"departure_date"`
	Reason                    *string   `json:"reason"`
	RestrictionOverrideReason *string   `json:"restriction_override_reason"`
}

func (f *UpdateForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.UnitID, rule.Required, rule.Min(1)),
		rule.Field(&f.ArrivalDate, rule.Required),
		rule.Field(&f.DepartureDate, rule.Required),
		rule.Field(&f.Reason, rule.Max(500)),
		rule.Field(&f.RestrictionOverrideReason, rule.Max(500)),
	)
}

func Update(r *web.Request) *web.Response {
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[UpdateForm]()
	if err != nil {
		return web.Fail(err)
	}

	prop := guards.CurrentProperty(r)
	stay, err := operations.UpdateStayTimeline(r, prop, models.CurrentUser(r), stayID, operations.TimelineEditInput{
		UnitID:                    form.UnitID,
		ArrivalDate:               form.ArrivalDate,
		DepartureDate:             form.DepartureDate,
		Reason:                    form.Reason,
		AllowRestrictionOverride:  guards.HasPermission(r, models.PermRatesOverride),
		RestrictionOverrideReason: form.RestrictionOverrideReason,
	})
	if err != nil {
		return mapTimelineError(err)
	}

	inertia.Flash(r, "toast", "Updated stay "+stay.Reference+".")
	return web.Redirect("/p/" + prop.Code + "/calendar")
}

func mapTimelineError(err error) *web.Response {
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	switch {
	case errors.Is(err, inventory.ErrUnitNotAvailable), errors.Is(err, ledger.ErrStayExpenseUnit), errors.Is(err, ledger.ErrOwnerUseOwner):
		return web.Invalid("unit_id", err.Error())
	case errors.Is(err, inventory.ErrInvalidStayDates),
		errors.Is(err, operations.ErrArrivalLocked),
		errors.Is(err, operations.ErrTimelineDateInPast),
		errors.Is(err, operations.ErrPostedNightImmutable):
		return web.Invalid("departure_date", err.Error())
	case errors.Is(err, inventory.ErrRestrictionBlocked):
		return web.Invalid("restriction_override_reason", err.Error())
	case errors.Is(err, operations.ErrStayNotEditable),
		errors.Is(err, inventory.ErrAdultsExceedUnitMax),
		errors.Is(err, inventory.ErrRatePlanMismatch),
		errors.Is(err, inventory.ErrRateMissing),
		errors.Is(err, operations.ErrTimelineTypeLocked):
		return web.Invalid("unit_id", err.Error())
	default:
		return web.Fail(err)
	}
}
