package cleaningtasknotes

import (
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

type NotesForm struct {
	Remark           *string `json:"remark"`
	NeedsMaintenance bool    `json:"needs_maintenance"`
}

func (f *NotesForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Remark, rule.Max(500)),
	)
}

func Update(r *web.Request) *web.Response {
	taskID, err := r.PathInt("task")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[NotesForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := appmiddleware.CurrentProperty(r)

	if _, err := actions.UpdateCleaningTaskNotes(r, prop, models.CurrentUser(r), taskID, form.Remark, form.NeedsMaintenance); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Cleaning notes saved.")
	return web.Redirect("/p/" + prop.Code + "/cleaning")
}
