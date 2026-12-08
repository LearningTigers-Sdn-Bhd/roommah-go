package unitassignments

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/inventory"
	"app/actions/ledger"
	"app/guards"
	"app/models"
)

type PreviewQuery struct {
	FromNight string `query:"from_night"`
}

type AssignUnitForm struct {
	UnitID    int64  `json:"unit_id"`
	BedID     *int64 `json:"bed_id"`
	FromNight string `json:"from_night"`
	Reason    string `json:"reason"`
}

func (f *AssignUnitForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.FromNight, rule.Max(20)),
		rule.Field(&f.Reason, rule.Max(500)),
	)
}

func Show(r *web.Request) *web.Response {
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}
	query, err := r.Query[PreviewQuery]()
	if err != nil {
		return web.Fail(err)
	}
	var fromNight *date.Date
	if query.FromNight != "" {
		parsed, err := date.Parse(query.FromNight)
		if err != nil {
			return web.Invalid("from_night", ledger.ErrNightInvalid.Error())
		}
		fromNight = &parsed
	}
	prop := guards.CurrentProperty(r)
	stay, err := model.Query[models.Stay]().WhereEq("property_id", prop.ID).WhereEq("id", stayID).With("unit_type").First(r)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	if stay.UnitType != nil && stay.UnitType.IsBedType() {
		preview, err := ledger.PreviewStayBedAssignment(r, prop, stayID, fromNight)
		if err != nil {
			return web.Fail(err)
		}
		return web.JSON(preview)
	}
	preview, err := ledger.PreviewStayUnitAssignment(r, prop, stayID, fromNight)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(preview)
}

func Store(r *web.Request) *web.Response {
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[AssignUnitForm]()
	if err != nil {
		return web.Fail(err)
	}
	var fromNight *date.Date
	if form.FromNight != "" {
		parsed, err := date.Parse(form.FromNight)
		if err != nil {
			return web.Invalid("from_night", ledger.ErrNightInvalid.Error())
		}
		fromNight = &parsed
	}
	prop := guards.CurrentProperty(r)
	if form.BedID != nil && *form.BedID > 0 {
		_, err = ledger.AssignStayBed(r, prop, models.CurrentUser(r), stayID, *form.BedID, fromNight, form.Reason)
	} else {
		if form.UnitID <= 0 {
			return web.Invalid("unit_id", "Choose a unit or bed.")
		}
		_, err = ledger.AssignStayUnit(r, prop, models.CurrentUser(r), stayID, form.UnitID, fromNight, form.Reason)
	}
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, ledger.ErrUnitAssignmentClosed), errors.Is(err, ledger.ErrNightInvalid),
		errors.Is(err, ledger.ErrNightInPast), errors.Is(err, ledger.ErrReasonRequired),
		errors.Is(err, ledger.ErrWholeStayRequired), errors.Is(err, ledger.ErrAssignmentUnchanged),
		errors.Is(err, inventory.ErrUnitNotAvailable), errors.Is(err, inventory.ErrBedNotAvailable):
		if form.BedID != nil && *form.BedID > 0 {
			return web.Invalid("bed_id", err.Error())
		}
		return web.Invalid("unit_id", err.Error())
	case err != nil:
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Unit assignment updated.")
	return web.Redirect(fmt.Sprintf("/p/%s/stays/%d", prop.Code, stayID))
}
