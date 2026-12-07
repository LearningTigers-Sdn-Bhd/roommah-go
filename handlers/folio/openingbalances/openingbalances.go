package openingbalances

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/models"
)

type OpeningForm struct {
	Amount       string `json:"amount"`
	LegacyNumber string `json:"legacy_number"`
}

func (f *OpeningForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Amount, rule.Required, rule.Max(20)),
		rule.Field(&f.LegacyNumber, rule.Max(40)),
	)
}

func Update(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[OpeningForm]()
	if err != nil {
		return web.Fail(err)
	}
	amount, err := numeric.Parse(form.Amount)
	if err != nil {
		return web.Invalid("amount", ledger.ErrOpeningAmount.Error())
	}
	err = ledger.SetOpeningBalance(r, prop, models.CurrentUser(r), stayID, amount, form.LegacyNumber)
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, ledger.ErrMigrationWindowClosed), errors.Is(err, ledger.ErrOpeningAmount), errors.Is(err, ledger.ErrFolioNotOpen),
		errors.Is(err, ledger.ErrBusinessDateClosed), errors.Is(err, ledger.ErrBusinessDateAuditing):
		return web.Invalid("amount", err.Error())
	case err != nil:
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Opening balance saved.")
	return web.Redirect(fmt.Sprintf("/p/%s/stays/%d/folio", prop.Code, stayID))
}
