// Package facilitysettings is Settings › Facilities and Settings › Activities. The URL picks the kind.
package facilitysettings

import (
	"errors"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/access"
	"app/actions/ledger"
	"app/guards"
	"app/handlers/facilities/facilityresponses"
	"app/models"
)

type Form struct {
	Name          string           `json:"name"`
	Code          string           `json:"code"`
	BookedBy      string           `json:"booked_by"`
	Capacity      int              `json:"capacity"`
	RateBasis     string           `json:"rate_basis"`
	ChargeByHand  bool             `json:"charge_by_hand"`
	DefaultAmount *numeric.Decimal `json:"default_amount"`
	PrivateAmount *numeric.Decimal `json:"private_amount"`
	NeedsGuide    bool             `json:"needs_guide"`
	NeedsBoat     bool             `json:"needs_boat"`
	Active        bool             `json:"active"`
	TaxIDs        []int64          `json:"tax_ids"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Code, rule.Max(32)),
		rule.Field(&f.BookedBy, rule.Required, rule.In("item", "person")),
		rule.Field(&f.Capacity, rule.Required, rule.Min(1), rule.Max(9999)),
		rule.Field(&f.RateBasis, rule.Required, rule.In("day", "session", "hour", "each")),
	)
}

func (f Form) input(kind models.FacilityKind) ledger.FacilityInput {
	in := ledger.FacilityInput{
		Kind: kind, Name: f.Name, Code: f.Code, BookedBy: models.FacilityBookedBy(f.BookedBy), Capacity: f.Capacity,
		RateBasis: models.FacilityRateBasis(f.RateBasis), DefaultAmount: f.DefaultAmount, PrivateAmount: f.PrivateAmount,
		NeedsGuide: f.NeedsGuide, NeedsBoat: f.NeedsBoat, Active: f.Active, TaxIDs: f.TaxIDs,
	}
	if f.ChargeByHand {
		in.DefaultAmount = nil
	}
	return in
}

// Kind is the kind the URL edits: activities under /settings/activities, facilities otherwise.
func Kind(r *web.Request) models.FacilityKind {
	if strings.Contains(r.URL.Path, "/settings/activities") {
		return models.FacilityKindActivity
	}
	return models.FacilityKindFacility
}

// Path is the settings page of a kind.
func Path(r *web.Request, kind models.FacilityKind) string {
	if kind == models.FacilityKindActivity {
		return facilityresponses.Base(r) + "/settings/activities"
	}
	return facilityresponses.Base(r) + "/settings/facilities"
}

func Index(r *web.Request) *web.Response {
	prop, kind := guards.CurrentProperty(r), Kind(r)
	rows, err := ledger.FacilityRows(r, prop.ID, kind)
	if err != nil {
		return web.Fail(err)
	}
	props, err := shared(r, kind)
	if err != nil {
		return web.Fail(err)
	}
	props["facilities"] = rows
	return inertia.Render("Settings/Facilities/Index", props)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if !form.ChargeByHand && form.DefaultAmount == nil {
		return web.Invalid("default_amount", "Enter a rate, or turn on Charge by hand.")
	}
	kind := Kind(r)
	f, err := ledger.CreateFacility(r, guards.CurrentProperty(r), models.CurrentUser(r), form.input(kind))
	return respondSave(r, err, Path(r, kind)+"/"+facilityresponses.ID(f.ID), f.Name+" added.")
}

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("facility")
	if err != nil {
		return web.Fail(err)
	}
	prop, kind := guards.CurrentProperty(r), Kind(r)
	row, err := ledger.FindFacilityRow(r, prop.ID, id, kind)
	if err != nil {
		return facilityresponses.Respond(r, err, "", "")
	}
	sessions, err := ledger.FacilitySessions(r, prop.ID, id)
	if err != nil {
		return web.Fail(err)
	}
	props, err := shared(r, kind)
	if err != nil {
		return web.Fail(err)
	}
	props["facility"], props["sessions"], props["lengths"] = row, sessions, sessionLengths()
	return inertia.Render("Settings/Facilities/Show", props)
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
	if !form.ChargeByHand && form.DefaultAmount == nil {
		return web.Invalid("default_amount", "Enter a rate, or turn on Charge by hand.")
	}
	prop, kind := guards.CurrentProperty(r), Kind(r)
	if _, err := ledger.FindFacilityRow(r, prop.ID, id, kind); err != nil {
		return facilityresponses.Respond(r, err, "", "")
	}
	f, err := ledger.UpdateFacility(r, prop, models.CurrentUser(r), id, form.input(kind))
	return respondSave(r, err, Path(r, kind)+"/"+facilityresponses.ID(id), f.Name+" saved.")
}

func respondSave(r *web.Request, err error, path, toast string) *web.Response {
	switch {
	case errors.Is(err, ledger.ErrFacilityNameTaken), errors.Is(err, ledger.ErrChargeItemNameTaken):
		return web.Invalid("name", err.Error())
	case errors.Is(err, access.ErrDuplicateCode):
		return web.Invalid("code", err.Error())
	default:
		return facilityresponses.Respond(r, err, path, toast)
	}
}

func shared(r *web.Request, kind models.FacilityKind) (inertia.Props, error) {
	type taxOption struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	}
	taxes, err := db.Select[taxOption](r, "select id, name from taxes where property_id = ? and enabled order by name", guards.CurrentProperty(r).ID)
	return inertia.Props{
		"kind": kind, "basePath": Path(r, kind), "taxes": taxes,
		"bookedByOptions": models.FacilityBookedByOptions(),
		"rateBasisOptions": map[string][]models.EnumOption{
			"item": models.FacilityRateBasisOptions(models.FacilityByItem), "person": models.FacilityRateBasisOptions(models.FacilityByPerson),
		},
		"currency": guards.CurrentProperty(r).Currency,
	}, err
}

func sessionLengths() []models.EnumOption {
	return []models.EnumOption{
		{Value: "0", Label: "Whole range"}, {Value: "30", Label: "30 minutes"}, {Value: "60", Label: "1 hour"},
		{Value: "90", Label: "1½ hours"}, {Value: "120", Label: "2 hours"}, {Value: "180", Label: "3 hours"}, {Value: "240", Label: "4 hours"},
	}
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("facility")
	if err != nil {
		return web.Fail(err)
	}
	kind := Kind(r)
	err = ledger.ArchiveFacility(r, guards.CurrentProperty(r), models.CurrentUser(r), kind, id)
	return facilityresponses.Respond(r, err, Path(r, kind), kind.Label()+" archived.")
}
