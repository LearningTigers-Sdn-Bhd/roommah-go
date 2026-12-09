package stayparties

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/inventory"
	"app/actions/ledger"
	"app/actions/transport"
	"app/guards"
	"app/models"
)

type partyForm struct {
	Adults    int   `json:"adults"`
	ChildAges []int `json:"child_ages"`
}

func Update(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[partyForm]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := transport.ChangeStayParty(r, prop, models.CurrentUser(r), stayID, form.Adults, form.ChildAges); err != nil {
		var refusal *transport.Refusal
		switch {
		case errors.As(err, &refusal):
			return web.Invalid("adults", refusal.Message)
		case db.IsNotFound(err):
			return web.Abort(http.StatusNotFound)
		case errors.Is(err, inventory.ErrStayAdultsInvalid), errors.Is(err, inventory.ErrAdultsExceedUnitMax):
			return web.Invalid("adults", err.Error())
		case errors.Is(err, inventory.ErrChildAgesInvalid), errors.Is(err, inventory.ErrChildPriceMissing):
			return web.Invalid("child_ages", err.Error())
		case errors.Is(err, ledger.ErrStayTransitionInvalid), errors.Is(err, ledger.ErrPackageNightsCharged), errors.Is(err, inventory.ErrPackagePriceMissing):
			return web.Invalid("adults", err.Error())
		default:
			return web.Fail(err)
		}
	}
	inertia.Flash(r, "toast", map[string]string{"type": "success", "message": "Party updated."})
	return web.Redirect(fmt.Sprintf("/p/%s/stays/%d", prop.Code, stayID))
}
