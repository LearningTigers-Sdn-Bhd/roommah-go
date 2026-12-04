package cleaningtaskstarts

import (
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	taskID, err := r.PathInt("task")
	if err != nil {
		return web.Fail(err)
	}
	prop := appmiddleware.CurrentProperty(r)
	if _, err := actions.StartCleaningTask(r, prop, models.CurrentUser(r), taskID); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, actions.ErrUnitBlockedForCleaning) ||
			errors.Is(err, actions.ErrCleaningAlreadyStarted) ||
			errors.Is(err, actions.ErrCleaningTransitionInvalid) {
			return web.Invalid("status", err.Error())
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Cleaning started.")
	return web.Redirect("/p/" + prop.Code + "/cleaning")
}
