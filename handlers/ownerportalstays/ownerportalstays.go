package ownerportalstays

import (
	"errors"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/owners"
	"app/guards"
)

type StaysQuery struct {
	From string `json:"from"`
	To   string `json:"to"`
	Unit *int64 `json:"unit"`
	Page int    `json:"page"`
}

func Index(r *web.Request) *web.Response {
	q, err := r.Query[StaysQuery]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentOwnerProperty(r)
	from := prop.BusinessDate.AddDays(-30)
	to := prop.BusinessDate.AddDays(90)
	if q.From != "" {
		parsed, err := date.Parse(q.From)
		if err != nil {
			return web.Invalid("from", "Use YYYY-MM-DD date format.")
		}
		from = parsed
	}
	if q.To != "" {
		parsed, err := date.Parse(q.To)
		if err != nil {
			return web.Invalid("to", "Use YYYY-MM-DD date format.")
		}
		to = parsed
	}

	owner := guards.CurrentUnitOwner(r)
	link := guards.CurrentOwnerLink(r)
	scope := owners.OwnerPortalScope{
		PropertyID: prop.ID, OwnerID: owner.ID, UserID: link.UserID, LinkID: link.ID,
	}
	page, err := owners.LoadOwnerStays(r, prop, scope, from, to, q.Unit, q.Page)
	if err != nil {
		if errors.Is(err, owners.ErrOwnerScopeNotFound) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, owners.ErrOwnerDateRangeTooLong) {
			return web.Invalid("to", err.Error())
		}
		return web.Fail(err)
	}
	return inertia.Render("Owner/Stays", inertia.Props{
		"stays":        page,
		"propertyCode": prop.Code,
	})
}

func Show(r *web.Request) *web.Response {
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	prop := guards.CurrentOwnerProperty(r)
	owner := guards.CurrentUnitOwner(r)
	link := guards.CurrentOwnerLink(r)
	scope := owners.OwnerPortalScope{
		PropertyID: prop.ID, OwnerID: owner.ID, UserID: link.UserID, LinkID: link.ID,
	}
	detail, err := owners.LoadOwnerStayDetail(r, prop, scope, stayID)
	if err != nil {
		if errors.Is(err, owners.ErrOwnerScopeNotFound) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	return inertia.Render("Owner/StayShow", inertia.Props{
		"stay":         detail,
		"propertyCode": prop.Code,
	})
}
