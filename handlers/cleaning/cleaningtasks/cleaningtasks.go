package cleaningtasks

import (
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/housekeeping"
	"app/actions/operations"
	"app/guards"
	"app/models"
)

type IndexQuery struct {
	Mine string `json:"mine"`
}

type StoreTaskForm struct {
	UnitID     int64   `json:"unit_id"`
	AssignedTo *int64  `json:"assigned_to"`
	IsPriority bool    `json:"is_priority"`
	Remark     *string `json:"remark"`
}

func (f *StoreTaskForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.UnitID, rule.Required, rule.Min(1)),
		rule.Field(&f.Remark, rule.Max(500)),
	)
}

func Index(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	q, _ := r.Query[IndexQuery]()
	mineOnly := q.Mine == "1" || q.Mine == "true"

	canUpdate := guards.HasPermission(r, models.PermCleaningUpdate)
	canAssign := guards.HasPermission(r, models.PermCleaningAssign)
	canInspect := guards.HasPermission(r, models.PermCleaningInspect)

	board, err := operations.BuildCleaningBoard(r, prop, models.CurrentUser(r), mineOnly, canUpdate, canInspect)
	if err != nil {
		return web.Fail(err)
	}

	layout, err := operations.LoadCleaningLayout(r, prop.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Cleaning/Index", inertia.Props{
		"layout":        layout,
		"columns":       operations.CleaningColumns,
		"statuses":      models.CleaningTaskStatusOptions(),
		"canEditLayout": guards.HasPermission(r, models.PermSettingsManage),
		"board":         board,
		"canUpdate":     canUpdate,
		"canAssign":     canAssign,
		"canInspect":    canInspect,
		"baseUrl":       "/p/" + prop.Code,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreTaskForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	_, err = housekeeping.CreateManualCleaningTask(r, prop, models.CurrentUser(r), housekeeping.ManualCleaningTaskInput{
		UnitID:     form.UnitID,
		AssignedTo: form.AssignedTo,
		IsPriority: form.IsPriority,
		Remark:     form.Remark,
	})
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, housekeeping.ErrAssigneeNotInProperty) {
			return web.Invalid("assigned_to", err.Error())
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Cleaning task created.")
	return web.Redirect("/p/" + prop.Code + "/cleaning")
}
