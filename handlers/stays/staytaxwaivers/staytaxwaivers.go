package staytaxwaivers

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/models"
)

type WaiverForm struct {
	StayIDs   []int64 `json:"stay_ids"`
	TaxIDs    []int64 `json:"tax_ids"`
	Reason    string  `json:"reason"`
	PaidTo    *string `json:"paid_to"`
	Reference string  `json:"reference"`
}

func (f *WaiverForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reason, rule.Required, rule.In(string(models.TaxPaidElsewhere), string(models.TaxGuestReceipt))),
		rule.Field(&f.Reference, rule.Required, rule.Max(120)),
		rule.Field(&f.PaidTo, rule.Max(120)),
	)
}

// Input turns the form into the waiver input.
func (f WaiverForm) Input() ledger.TaxWaiverInput {
	return ledger.TaxWaiverInput{TaxIDs: f.TaxIDs, Reason: models.TaxWaiverReason(f.Reason), PaidTo: f.PaidTo, Reference: f.Reference}
}

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[WaiverForm]()
	if err != nil {
		return web.Fail(err)
	}
	_, err = ledger.WaiveStayTax(r, prop, models.CurrentUser(r), stayID, form.Input())
	return Respond(r, fmt.Sprintf("/p/%s/stays/%d/folio", prop.Code, stayID), err, "Tax waived.")
}

func Destroy(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}
	taxID, err := r.PathInt("tax")
	if err != nil {
		return web.Fail(err)
	}
	err = ledger.RemoveStayTaxWaiver(r, prop, models.CurrentUser(r), stayID, taxID)
	return Respond(r, fmt.Sprintf("/p/%s/stays/%d/folio", prop.Code, stayID), err, "Tax will be charged again on nights not posted yet.")
}

// Respond maps a waiver result to a field error or a redirect.
func Respond(r *web.Request, to string, err error, toast string) *web.Response {
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, ledger.ErrStayNotWaivable), errors.Is(err, ledger.ErrWaiverTaxes), errors.Is(err, ledger.ErrTaxAlreadyWaived),
		errors.Is(err, ledger.ErrWaiverNotFound), errors.Is(err, ledger.ErrFolioNotOpen),
		errors.Is(err, ledger.ErrBusinessDateClosed), errors.Is(err, ledger.ErrBusinessDateAuditing):
		return web.Invalid("tax_ids", err.Error())
	case errors.Is(err, ledger.ErrWaiverPaidTo):
		return web.Invalid("paid_to", err.Error())
	case err != nil:
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", toast)
	return web.Redirect(to)
}
