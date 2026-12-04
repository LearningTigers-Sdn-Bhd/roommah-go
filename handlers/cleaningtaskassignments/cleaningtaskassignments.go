package cleaningtaskassignments

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

type AssignmentForm struct {
	AssignedTo       *string `json:"assigned_to"`
	IsPriority       bool    `json:"is_priority"`
	ClearMaintenance bool    `json:"clear_maintenance"`
}

func Update(r *web.Request) *web.Response {
	taskID, err := r.PathInt("task")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[AssignmentForm]()
	if err != nil {
		return web.Fail(err)
	}
	assignedID, err := parseOptionalUserID(form.AssignedTo)
	if err != nil {
		return web.Invalid("assigned_to", "Select a valid cleaner.")
	}
	prop := appmiddleware.CurrentProperty(r)

	if _, err := actions.UpdateCleaningTaskAssignment(r, prop, models.CurrentUser(r), taskID, assignedID, form.IsPriority, form.ClearMaintenance); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, actions.ErrAssigneeNotInProperty) {
			return web.Invalid("assigned_to", err.Error())
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Cleaning assignment updated.")
	return web.Redirect("/p/" + prop.Code + "/cleaning")
}

func parseOptionalUserID(raw *string) (*int64, error) {
	if raw == nil {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*raw)
	if trimmed == "" || trimmed == "unassigned" {
		return nil, nil
	}
	id, err := strconv.ParseInt(trimmed, 10, 64)
	if err != nil || id <= 0 {
		return nil, errors.New("invalid user id")
	}
	return &id, nil
}
