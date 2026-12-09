package facilitysessions

import (
	"strconv"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/handlers/facilities/facilityresponses"
	"app/handlers/facilities/facilitysettings"
	"app/models"
)

const clock = "^([01][0-9]|2[0-3]):[0-5][0-9]$"

type Form struct {
	StartsAt string `json:"starts_at"`
	EndsAt   string `json:"ends_at"`
	Length   int    `json:"length"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.StartsAt, rule.Required, rule.Regex(clock)),
		rule.Field(&f.EndsAt, rule.Required, rule.Regex(clock)),
		rule.Field(&f.Length, rule.Min(0), rule.Max(240)),
	)
}

func facility(r *web.Request) (int64, string, *web.Response) {
	id, err := r.PathInt("facility")
	if err != nil {
		return 0, "", web.Fail(err)
	}
	kind := facilitysettings.Kind(r)
	if _, err := ledger.FindFacilityRow(r, guards.CurrentProperty(r).ID, id, kind); err != nil {
		return 0, "", facilityresponses.Respond(r, err, "", "")
	}
	return id, facilitysettings.Path(r, kind) + "/" + facilityresponses.ID(id), nil
}

func Store(r *web.Request) *web.Response {
	id, path, fail := facility(r)
	if fail != nil {
		return fail
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	added, err := ledger.AddFacilitySessions(r, guards.CurrentProperty(r), models.CurrentUser(r), id, form.StartsAt, form.EndsAt, form.Length)
	return facilityresponses.Respond(r, err, path, strconv.Itoa(added)+" sessions added.")
}

func Update(r *web.Request) *web.Response {
	id, path, fail := facility(r)
	if fail != nil {
		return fail
	}
	sessionID, err := r.PathInt("session")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	err = ledger.SaveFacilitySession(r, guards.CurrentProperty(r), models.CurrentUser(r), id, sessionID, form.StartsAt, form.EndsAt)
	return facilityresponses.Respond(r, err, path, "Session saved.")
}

func Destroy(r *web.Request) *web.Response {
	id, path, fail := facility(r)
	if fail != nil {
		return fail
	}
	sessionID, err := r.PathInt("session")
	if err != nil {
		return web.Fail(err)
	}
	err = ledger.DeleteFacilitySession(r, guards.CurrentProperty(r), models.CurrentUser(r), id, sessionID)
	return facilityresponses.Respond(r, err, path, "Session deleted.")
}
