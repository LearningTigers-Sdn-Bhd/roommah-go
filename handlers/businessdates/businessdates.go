package businessdates

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
)

func Store(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)

	updated, err := actions.AdvanceBusinessDate(r, prop)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Business date advanced to %s.", updated.BusinessDate.String()))
	return web.Back()
}
