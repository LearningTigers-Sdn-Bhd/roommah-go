package packagelinkedcancellations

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

type cancelForm struct {
	LinkedStayID int64  `json:"linked_stay_id"`
	Reason       string `json:"reason"`
}

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[cancelForm]()
	if err != nil {
		return web.Fail(err)
	}
	redirectURL := fmt.Sprintf("/p/%s/stays/%d", prop.Code, stayID)
	err = ledger.CancelLinkedPackageStay(r, prop, models.CurrentUser(r), stayID, form.LinkedStayID, form.Reason)
	switch {
	case err == nil:
		inertia.Flash(r, "toast", map[string]string{"type": "success", "message": "Linked partner stay cancelled."})
		return web.Redirect(redirectURL)
	case errors.Is(err, ledger.ErrPackageStayNotPartner):
		inertia.Flash(r, "toast", map[string]string{"type": "error", "message": "Cancel the selling stay in its own Cancel reservation dialog."})
		return web.Redirect(redirectURL)
	case errors.Is(err, ledger.ErrPackageNothingToCancel):
		inertia.Flash(r, "toast", map[string]string{"type": "error", "message": "That stay has no confirmed unit left to cancel."})
		return web.Redirect(redirectURL)
	case errors.Is(err, ledger.ErrPackageStayNotLinked), errors.Is(err, ledger.ErrPartnerAccessDenied):
		return web.Abort(http.StatusNotFound)
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	default:
		return web.Fail(err)
	}
}
