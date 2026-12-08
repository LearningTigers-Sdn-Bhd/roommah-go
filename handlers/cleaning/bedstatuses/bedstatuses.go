package bedstatuses

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/housekeeping"
	"app/guards"
	"app/models"
)

type StatusForm struct {
	Status models.HousekeepingStatus `json:"status"`
}

func (f *StatusForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.Required),
	)
}

func Update(r *web.Request) *web.Response {
	unitID, err := r.PathInt("unit")
	if err != nil {
		return web.Fail(err)
	}
	bedID, err := r.PathInt("bed")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[StatusForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	canInspect := guards.HasPermission(r, models.PermCleaningInspect)
	bed, err := housekeeping.UpdateBedHousekeepingStatus(r, prop, models.CurrentUser(r), unitID, bedID, form.Status, canInspect)
	if err != nil {
		switch {
		case db.IsNotFound(err):
			return web.Abort(http.StatusNotFound)
		case errors.Is(err, housekeeping.ErrInspectPermissionRequired):
			return web.Abort(http.StatusForbidden)
		case errors.Is(err, housekeeping.ErrBedStatusInvalid),
			errors.Is(err, housekeeping.ErrBedStatusTransitionInvalid),
			errors.Is(err, housekeeping.ErrBedBlockedForCleaning):
			return web.Invalid("status", err.Error())
		default:
			return web.Fail(err)
		}
	}
	unit, _ := model.Find[models.Unit](r, unitID)
	inertia.Flash(r, "toast", fmt.Sprintf("Bed %s %s is now %s.", unit.Name, bed.Label, bed.HousekeepingStatus.Label()))
	return web.Redirect("/p/" + prop.Code + "/cleaning")
}
