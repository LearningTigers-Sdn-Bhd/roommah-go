package auditexceptionretries

import (
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/handlers/operations/auditresponses"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("exception")
	if err != nil {
		return web.Fail(err)
	}
	return auditresponses.Action(ledger.RetryAuditRoomCharge(r, guards.CurrentProperty(r), models.CurrentUser(r), id))
}
