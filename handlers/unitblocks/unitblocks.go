package unitblocks

import (
	"errors"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

type BlockForm struct {
	UnitID   int64                  `json:"unit_id"`
	Reason   models.UnitBlockReason `json:"reason"`
	StartsOn date.Date              `json:"starts_on"`
	EndsOn   date.Date              `json:"ends_on"`
	Notes    *string                `json:"notes"`
}

func (f *BlockForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reason, rule.Required),
		rule.Field(&f.StartsOn, rule.Required),
		rule.Field(&f.EndsOn, rule.Required),
	)
}

func Index(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	blocks, err := model.Query[models.UnitBlock]().WhereEq("property_id", prop.ID).OrderByDesc("starts_on").OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	units, err := model.Query[models.Unit]().WhereEq("property_id", prop.ID).WhereNull("archived_at").OrderBy("position").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Units/Blocks", inertia.Props{
		"blocks":        blocks,
		"units":         units,
		"reasonOptions": models.UnitBlockReasonOptions(),
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[BlockForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := appmiddleware.CurrentProperty(r)
	_, err = actions.CreateUnitBlock(r, prop, models.CurrentUser(r), actions.UnitBlockInput{
		UnitID:   form.UnitID,
		Reason:   form.Reason,
		StartsOn: form.StartsOn,
		EndsOn:   form.EndsOn,
		Notes:    form.Notes,
	})
	if err != nil {
		return blockError(err)
	}

	return web.Redirect("/p/"+prop.Code+"/unit-blocks").With("status", "Unit blocked.")
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("block")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[BlockForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := appmiddleware.CurrentProperty(r)
	_, err = actions.UpdateUnitBlock(r, prop, models.CurrentUser(r), id, actions.UnitBlockInput{
		Reason:   form.Reason,
		StartsOn: form.StartsOn,
		EndsOn:   form.EndsOn,
		Notes:    form.Notes,
	})
	if err != nil {
		return blockError(err)
	}

	return web.Redirect("/p/"+prop.Code+"/unit-blocks").With("status", "Unit block updated.")
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("block")
	if err != nil {
		return web.Fail(err)
	}
	prop := appmiddleware.CurrentProperty(r)
	if err := actions.CancelUnitBlock(r, prop, models.CurrentUser(r), id); err != nil {
		return blockError(err)
	}

	return web.Redirect("/p/"+prop.Code+"/unit-blocks").With("status", "Unit block cancelled.")
}

func blockError(err error) *web.Response {
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	switch {
	case errors.Is(err, actions.ErrBlockNotesRequired):
		return web.Invalid("notes", err.Error())
	case errors.Is(err, actions.ErrBlockReasonInvalid):
		return web.Invalid("reason", err.Error())
	case errors.Is(err, actions.ErrBlockPastStart),
		errors.Is(err, actions.ErrBlockInvalidRange),
		errors.Is(err, actions.ErrBlockStartLocked),
		errors.Is(err, actions.ErrBlockOverlap),
		errors.Is(err, actions.ErrBlockHasStay),
		errors.Is(err, actions.ErrBlockUnitArchived),
		errors.Is(err, actions.ErrBlockNotEditable),
		errors.Is(err, actions.ErrBlockCannotCancel):
		return web.Invalid("starts_on", err.Error())
	default:
		return web.Fail(err)
	}
}
