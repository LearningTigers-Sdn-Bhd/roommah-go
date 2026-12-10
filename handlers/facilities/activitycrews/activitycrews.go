// Package activitycrews assigns a guide and boat to one activity slot.
package activitycrews

import (
	"go.laravel.com/date"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/handlers/facilities/facilityresponses"
	"app/models"
)

const clock = "^([01][0-9]|2[0-3]):[0-5][0-9]$"

type Form struct {
	Date            date.Date `json:"date"`
	StartsAt        string    `json:"starts_at"`
	EndsAt          string    `json:"ends_at"`
	FacilityGuideID *int64    `json:"facility_guide_id"`
	FacilityBoatID  *int64    `json:"facility_boat_id"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Date, rule.Required),
		rule.Field(&f.StartsAt, rule.Required, rule.Regex(clock)),
		rule.Field(&f.EndsAt, rule.Required, rule.Regex(clock)),
	)
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("facility")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	if _, err := ledger.FindFacilityRow(r, prop.ID, id, ""); err != nil {
		return facilityresponses.Respond(r, err, "", "")
	}
	err = ledger.AssignFacilitySlotCrew(r, prop, models.CurrentUser(r), id, ledger.SlotCrewInput{
		Date: form.Date, StartsAt: form.StartsAt, EndsAt: form.EndsAt,
		GuideID: form.FacilityGuideID, BoatID: form.FacilityBoatID,
	})
	return facilityresponses.Respond(r, err, facilityresponses.Base(r)+"/activities?view=day&date="+form.Date.String(), "")
}
