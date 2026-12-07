package chargeitemtaxes

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/actions/access"
	"app/guards"
	"app/models"
)

type TaxForm struct {
	TaxIDs []int64 `json:"tax_ids"`
}

func (f *TaxForm) Rules() validation.Rules { return validation.For(f) }

func Update(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	itemID, err := r.PathInt("item")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[TaxForm]()
	if err != nil {
		return web.Fail(err)
	}
	err = access.SetChargeItemTaxes(r, prop, models.CurrentUser(r), itemID, form.TaxIDs)
	return Respond(r, prop, err, "Charge item taxes saved.")
}

// Respond maps a tax link result to a redirect back to the catalogues page.
func Respond(r *web.Request, prop *models.Property, err error, toast string) *web.Response {
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, access.ErrTaxNotFound):
		return web.Invalid("tax_ids", err.Error())
	case err != nil:
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", toast)
	return web.Redirect(fmt.Sprintf("/p/%s/settings/catalogues", prop.Code))
}
