package linetaxes

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/access"
	"app/actions/ledger"
	"app/guards"
	"app/models"
)

type AddTaxForm struct {
	TaxIDs []int64 `json:"tax_ids"`
	Key    string  `json:"key"`
}

func (f *AddTaxForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Key, rule.Required, rule.Max(60), rule.AlphaDash))
}

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	stayID, lineID, err := linePath(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[AddTaxForm]()
	if err != nil {
		return web.Fail(err)
	}
	err = ledger.AddLineTax(r, prop, models.CurrentUser(r), stayID, lineID, form.TaxIDs, form.Key)
	return respond(r, prop, stayID, err, "Tax added.")
}

func Destroy(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	stayID, lineID, err := linePath(r)
	if err != nil {
		return web.Fail(err)
	}
	taxLineID, err := r.PathInt("tax")
	if err != nil {
		return web.Fail(err)
	}
	err = ledger.RemoveLineTax(r, prop, models.CurrentUser(r), stayID, lineID, taxLineID)
	return respond(r, prop, stayID, err, "Tax removed.")
}

func linePath(r *web.Request) (int64, int64, error) {
	stayID, err := r.PathInt("stay")
	if err != nil {
		return 0, 0, err
	}
	lineID, err := r.PathInt("line")
	return stayID, lineID, err
}

func respond(r *web.Request, prop *models.Property, stayID int64, err error, toast string) *web.Response {
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, ledger.ErrNotAChargeLine), errors.Is(err, ledger.ErrTaxNotAvailable), errors.Is(err, ledger.ErrTaxAlreadyOnLine),
		errors.Is(err, ledger.ErrTaxInclusiveOnLine), errors.Is(err, ledger.ErrTaxNotOnLine), errors.Is(err, ledger.ErrLineHasDiscount),
		errors.Is(err, ledger.ErrFolioNotOpen), errors.Is(err, ledger.ErrBusinessDateClosed), errors.Is(err, ledger.ErrBusinessDateAuditing),
		errors.Is(err, access.ErrInclusiveTaxExceedsAmount):
		return web.Invalid("tax_ids", err.Error())
	case err != nil:
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", toast)
	return web.Redirect(fmt.Sprintf("/p/%s/stays/%d/folio", prop.Code, stayID))
}
