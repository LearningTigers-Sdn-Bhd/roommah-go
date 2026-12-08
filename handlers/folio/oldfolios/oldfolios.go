package oldfolios

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}
	data, err := ledger.OldFolioPage(r, prop, stayID)
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, ledger.ErrMigrationWindowClosed):
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect(fmt.Sprintf("/p/%s/stays/%d/folio", prop.Code, stayID))
	case err != nil:
		return web.Fail(err)
	}
	return inertia.Render("Stays/OldFolio", inertia.Props{
		"oldFolio": data,
		"saveUrl":  fmt.Sprintf("/p/%s/stays/%d/old-folio", prop.Code, stayID),
		"folioUrl": fmt.Sprintf("/p/%s/stays/%d/folio", prop.Code, stayID),
	})
}

func Update(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}
	input, err := r.Bind[ledger.SaveOldFolioInput]()
	if err != nil {
		return web.Fail(err)
	}
	result, err := ledger.SaveOldFolio(r, prop, models.CurrentUser(r), stayID, input)
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, ledger.ErrMigrationWindowClosed), errors.Is(err, ledger.ErrTooManyOldFolioRows),
		errors.Is(err, ledger.ErrNothingToSave), errors.Is(err, ledger.ErrDateNotBeforeGoLive),
		errors.Is(err, ledger.ErrOldFolioRowInvalid), errors.Is(err, ledger.ErrOldFolioDuplicateKey),
		errors.Is(err, ledger.ErrOldFolioItemNotFound), errors.Is(err, ledger.ErrOldPaymentReferenceRequired),
		errors.Is(err, ledger.ErrAmountInvalid), errors.Is(err, ledger.ErrFolioNotOpen),
		errors.Is(err, ledger.ErrBusinessDateClosed), errors.Is(err, ledger.ErrBusinessDateAuditing):
		return web.Invalid("rows", err.Error())
	case err != nil:
		return web.Fail(err)
	}
	if !result.Replayed {
		inertia.Flash(r, "toast", oldFolioToast(result))
	}
	return web.Redirect(fmt.Sprintf("/p/%s/stays/%d/folio", prop.Code, stayID))
}

func oldFolioToast(result ledger.SaveOldFolioResult) string {
	if result.AddedCount == 0 && result.ChangedCount == 0 && result.RemovedCount > 0 {
		return fmt.Sprintf("%d lines removed.", result.RemovedCount)
	}
	return "Old folio saved."
}
