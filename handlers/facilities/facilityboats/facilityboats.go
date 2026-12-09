// Package facilityboats is the Boats tab of Settings › Activities.
package facilityboats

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
	Name   string `json:"name"`
	Seats  *int   `json:"seats"`
	Active bool   `json:"active"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Seats, rule.Min(1), rule.Max(999)),
	)
}

type boatRow struct {
	ID               int64  `json:"id"`
	Name             string `json:"name"`
	Seats            *int   `json:"seats"`
	Active           bool   `json:"active"`
	UpcomingSessions int    `json:"upcoming_sessions" db:"upcoming_sessions"`
}

func path(r *web.Request) string { return facilityresponses.Base(r) + "/settings/activities/boats" }

func Index(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	rows, err := db.Select[boatRow](r, `
		select b.id, b.name, b.seats, b.active,
			(select count(*) from facility_slot_crews sc where sc.property_id = b.property_id and sc.facility_boat_id = b.id and sc.slot_date >= ?) as upcoming_sessions
		from facility_boats b where b.property_id = ? and b.deleted_at is null order by b.name`, prop.BusinessDate, prop.ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Settings/Facilities/Crew", inertia.Props{
		"tab": "boats", "rows": rows, "basePath": path(r), "activitiesPath": facilityresponses.Base(r) + "/settings/activities",
	})
}

func Store(r *web.Request) *web.Response {
	return save(r, 0)
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("boat")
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
	_, err = ledger.SaveFacilityCrew(r, guards.CurrentProperty(r), models.CurrentUser(r), ledger.BoatsTable, id, ledger.CrewInput{
		Name: form.Name, Seats: form.Seats, Active: form.Active,
	})
	if errors.Is(err, ledger.ErrCrewNameTaken) {
		return web.Invalid("name", err.Error())
	}
	return facilityresponses.Respond(r, err, path(r), form.Name+" saved.")
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("boat")
	if err != nil {
		return web.Fail(err)
	}
	err = ledger.DeleteFacilityCrew(r, guards.CurrentProperty(r), models.CurrentUser(r), ledger.BoatsTable, id)
	return facilityresponses.Respond(r, err, path(r), "Deleted.")
}
