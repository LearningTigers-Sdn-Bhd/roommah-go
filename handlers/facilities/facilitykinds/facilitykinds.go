package facilitykinds

import (
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/handlers/facilities/facilityresponses"
	"app/handlers/facilities/facilitysettings"
	"app/models"
)

// Update moves a facility to the other settings page.
func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("facility")
	if err != nil {
		return web.Fail(err)
	}
	prop, from := guards.CurrentProperty(r), facilitysettings.Kind(r)
	if _, err := ledger.FindFacilityRow(r, prop.ID, id, from); err != nil {
		return facilityresponses.Respond(r, err, "", "")
	}
	to := models.FacilityKindActivity
	label := "Activities"
	if from == models.FacilityKindActivity {
		to, label = models.FacilityKindFacility, "Facilities"
	}
	f, err := ledger.ChangeFacilityKind(r, prop, models.CurrentUser(r), id, to)
	return facilityresponses.Respond(r, err, facilitysettings.Path(r, to)+"/"+facilityresponses.ID(id), f.Name+" moved to "+label+".")
}
