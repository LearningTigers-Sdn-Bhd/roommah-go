// Package facilityguides is the Guides tab of Settings › Activities.
package facilityguides

import (
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/handlers/facilities/facilityresponses"
	"app/models"
)

type Form struct {
	Name   string  `json:"name"`
	Phone  *string `json:"phone"`
	Active bool    `json:"active"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Phone, rule.Max(40)),
	)
}

type guideRow struct {
	ID               int64   `json:"id"`
	Name             string  `json:"name"`
	Phone            *string `json:"phone"`
	Active           bool    `json:"active"`
	UpcomingSessions int     `json:"upcoming_sessions" db:"upcoming_sessions"`
}

func path(r *web.Request) string { return facilityresponses.Base(r) + "/settings/activities/guides" }

func Index(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	rows, err := db.Select[guideRow](r, `
		select g.id, g.name, g.phone, g.active,
			(select count(*) from facility_slot_crews sc where sc.property_id = g.property_id and sc.facility_guide_id = g.id and sc.slot_date >= ?) as upcoming_sessions
		from facility_guides g where g.property_id = ? and g.deleted_at is null order by g.name`, prop.BusinessDate, prop.ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Settings/Facilities/Crew", inertia.Props{
		"tab": "guides", "rows": rows, "basePath": path(r), "activitiesPath": facilityresponses.Base(r) + "/settings/activities",
	})
}

func Store(r *web.Request) *web.Response {
	return save(r, 0)
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("guide")
	if err != nil {
		return web.Fail(err)
	}
	return save(r, id)
}

func save(r *web.Request, id int64) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	_, err = ledger.SaveFacilityCrew(r, guards.CurrentProperty(r), models.CurrentUser(r), ledger.GuidesTable, id, ledger.CrewInput{
		Name: form.Name, Phone: form.Phone, Active: form.Active,
	})
	if errors.Is(err, ledger.ErrCrewNameTaken) {
		return web.Invalid("name", err.Error())
	}
	return facilityresponses.Respond(r, err, path(r), form.Name+" saved.")
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("guide")
	if err != nil {
		return web.Fail(err)
	}
	err = ledger.DeleteFacilityCrew(r, guards.CurrentProperty(r), models.CurrentUser(r), ledger.GuidesTable, id)
	return facilityresponses.Respond(r, err, path(r), "Deleted.")
}
