package taxmoveundos

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/handlers/folio/groupfolios"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	groupID, err := r.PathInt("group")
	if err != nil {
		return web.Fail(err)
	}
	folioID, err := r.PathInt("folio")
	if err != nil {
		return web.Fail(err)
	}
	lineID, err := r.PathInt("line")
	if err != nil {
		return web.Fail(err)
	}
	count, err := ledger.UndoCollectedTaxMove(r, guards.CurrentProperty(r), models.CurrentUser(r), groupID, folioID, lineID)
	if err == nil {
		label := "taxes"
		if count == 1 {
			label = "tax"
		}
		inertia.Flash(r, "toast", fmt.Sprintf("%d %s moved back to the guest folio.", count, label))
	}
	return groupfolios.Respond(r, groupID, err)
}
