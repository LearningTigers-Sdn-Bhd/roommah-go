package guestmatches

import (
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ledger.GuestMatchInput]()
	if err != nil {
		return web.Fail(err)
	}
	matches, err := ledger.MatchGuests(r, guards.CurrentProperty(r), form, guards.HasPermission(r, models.PermGuestsViewDocuments))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"matches": matches}).WithHeader("Cache-Control", "private, no-store")
}
