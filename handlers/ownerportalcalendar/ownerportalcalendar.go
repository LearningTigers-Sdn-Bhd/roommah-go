package ownerportalcalendar

import (
	"errors"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/owners"
	"app/guards"
)

type CalendarQuery struct {
	Month string `json:"month"`
}

func Show(r *web.Request) *web.Response {
	q, err := r.Query[CalendarQuery]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentOwnerProperty(r)
	owner := guards.CurrentUnitOwner(r)
	link := guards.CurrentOwnerLink(r)
	scope := owners.OwnerPortalScope{
		PropertyID: prop.ID, OwnerID: owner.ID, UserID: link.UserID, LinkID: link.ID,
	}
	cal, err := owners.LoadOwnerCalendar(r, prop, scope, q.Month)
	if err != nil {
		if errors.Is(err, owners.ErrOwnerInvalidMonth) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	return inertia.Render("Owner/Calendar", inertia.Props{
		"calendar":     cal,
		"propertyCode": prop.Code,
	})
}
