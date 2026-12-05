package ownerportalpayouts

import (
	"errors"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
)

func Index(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentOwnerProperty(r)
	owner := appmiddleware.CurrentUnitOwner(r)
	link := appmiddleware.CurrentOwnerLink(r)
	scope := actions.OwnerPortalScope{PropertyID: prop.ID, OwnerID: owner.ID, UserID: link.UserID, LinkID: link.ID}

	payouts, err := actions.LoadOwnerPortalPayouts(r, scope)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Owner/Payouts", inertia.Props{
		"payouts":  payouts,
		"currency": prop.Currency,
		"baseUrl":  "/owner/" + prop.Code,
	})
}

func Show(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentOwnerProperty(r)
	owner := appmiddleware.CurrentUnitOwner(r)
	link := appmiddleware.CurrentOwnerLink(r)
	scope := actions.OwnerPortalScope{PropertyID: prop.ID, OwnerID: owner.ID, UserID: link.UserID, LinkID: link.ID}
	payoutID, err := r.PathInt("payout")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	payout, err := actions.LoadOwnerPortalPayoutDetail(r, scope, payoutID)
	if err != nil {
		if errors.Is(err, actions.ErrOwnerScopeNotFound) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	return inertia.Render("Owner/PayoutShow", inertia.Props{
		"payout":   payout,
		"currency": prop.Currency,
		"baseUrl":  "/owner/" + prop.Code,
	})
}
