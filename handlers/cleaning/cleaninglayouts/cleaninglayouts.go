package cleaninglayouts

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/operations"
	"app/guards"
	"app/models"
)

func Update(r *web.Request) *web.Response {
	layout, err := r.Bind[operations.CleaningLayout]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	err = operations.SaveCleaningLayout(r, prop.ID, models.CurrentUser(r), layout)
	if errors.Is(err, operations.ErrCleaningColumns) {
		return web.Invalid("columns", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Cleaning layout saved.")
	return web.Redirect("/p/" + prop.Code + "/cleaning")
}
