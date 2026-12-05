package ownerportalcalendar

import (
	"errors"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
)

type CalendarQuery struct {
	Month string `json:"month"`
}

func Show(r *web.Request) *web.Response {
	q, err := r.Query[CalendarQuery]()
	if err != nil {
		return web.Fail(err)
	}
	prop := appmiddleware.CurrentOwnerProperty(r)
	owner := appmiddleware.CurrentUnitOwner(r)
	link := appmiddleware.CurrentOwnerLink(r)
	scope := actions.OwnerPortalScope{
		PropertyID: prop.ID, OwnerID: owner.ID, UserID: link.UserID, LinkID: link.ID,
	}
	cal, err := actions.LoadOwnerCalendar(r, prop, scope, q.Month)
	if err != nil {
		if errors.Is(err, actions.ErrOwnerInvalidMonth) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	return inertia.Render("Owner/Calendar", inertia.Props{
		"calendar":     cal,
		"propertyCode": prop.Code,
	})
}
