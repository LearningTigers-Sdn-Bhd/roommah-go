package stays

import (
	"go.laravel.com/web"

	"app/guards"
	"app/models"
)

func guestMatchesURL(r *web.Request, code string) string {
	if guards.HasPermission(r, models.PermGuestsView) {
		return "/p/" + code + "/guests/matches"
	}
	return ""
}
