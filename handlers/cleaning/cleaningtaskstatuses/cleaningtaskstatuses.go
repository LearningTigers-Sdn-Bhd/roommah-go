package cleaningtaskstatuses

import (
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/housekeeping"
	"app/guards"
	"app/models"
)

type StatusForm struct {
	Status models.CleaningTaskStatus `json:"status"`
}

func (f *StatusForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.Required),
	)
}

func Update(r *web.Request) *web.Response {
	taskID, err := r.PathInt("task")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[StatusForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	canInspect := guards.HasPermission(r, models.PermCleaningInspect)

	if _, err := housekeeping.UpdateCleaningTaskStatus(r, prop, models.CurrentUser(r), taskID, form.Status, canInspect); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, housekeeping.ErrInspectPermissionRequired) {
			return web.Abort(http.StatusForbidden)
		}
		if errors.Is(err, housekeeping.ErrUnitBlockedForCleaning) || errors.Is(err, housekeeping.ErrCleaningTransitionInvalid) {
			return web.Invalid("status", err.Error())
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Cleaning status updated.")
	return web.Redirect("/p/" + prop.Code + "/cleaning")
}
