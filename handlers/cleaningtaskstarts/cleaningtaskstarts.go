package cleaningtaskstarts

import (
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/housekeeping"
	"app/guards"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	taskID, err := r.PathInt("task")
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	if _, err := housekeeping.StartCleaningTask(r, prop, models.CurrentUser(r), taskID); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, housekeeping.ErrUnitBlockedForCleaning) ||
			errors.Is(err, housekeeping.ErrCleaningAlreadyStarted) ||
			errors.Is(err, housekeeping.ErrCleaningTransitionInvalid) {
			return web.Invalid("status", err.Error())
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Cleaning started.")
	return web.Redirect("/p/" + prop.Code + "/cleaning")
}
