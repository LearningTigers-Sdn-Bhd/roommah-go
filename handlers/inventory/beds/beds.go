package beds

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/inventory"
	"app/guards"
	"app/models"
)

type BedForm struct {
	Label string `json:"label"`
}

func (f *BedForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Label, rule.Required, rule.Max(30)),
	)
}

func Store(r *web.Request) *web.Response {
	unitID, err := r.PathInt("unit")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[BedForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	bed, err := inventory.CreateBed(r, prop, models.CurrentUser(r), unitID, form.Label)
	if err != nil {
		return mapBedError(r, prop.Code, err)
	}
	inertia.Flash(r, "toast", fmt.Sprintf("Bed %s created.", bed.Label))
	return web.Redirect(returnURL(r, prop.Code))
}

func Update(r *web.Request) *web.Response {
	unitID, err := r.PathInt("unit")
	if err != nil {
		return web.Fail(err)
	}
	bedID, err := r.PathInt("bed")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[BedForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	bed, err := inventory.UpdateBed(r, prop, models.CurrentUser(r), unitID, bedID, form.Label)
	if err != nil {
		return mapBedError(r, prop.Code, err)
	}
	inertia.Flash(r, "toast", fmt.Sprintf("Bed %s saved.", bed.Label))
	return web.Redirect(returnURL(r, prop.Code))
}

func mapBedError(r *web.Request, code string, err error) *web.Response {
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	switch {
	case errors.Is(err, inventory.ErrBedLabelInvalid), errors.Is(err, inventory.ErrBedLabelTaken):
		return web.Invalid("label", err.Error())
	case errors.Is(err, inventory.ErrBedUnitNotDorm), errors.Is(err, inventory.ErrBedArchived):
		inertia.Flash(r, "error", err.Error())
		return web.Redirect(returnURL(r, code))
	default:
		return web.Fail(err)
	}
}

func returnURL(r *web.Request, code string) string {
	ref := strings.TrimSpace(r.Header.Get("Referer"))
	if strings.HasPrefix(ref, "/p/"+code+"/") {
		return ref
	}
	return "/p/" + code + "/units"
}
