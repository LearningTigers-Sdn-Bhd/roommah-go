package staffaimessages

import (
	"go.laravel.com/web"

	"app/actions/aiassistant"
	"app/guards"
	"app/handlers/guests/guestaimessages"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	return guestaimessages.History(r, guards.CurrentProperty(r), staffAccess(r))
}

func Store(r *web.Request) *web.Response {
	return guestaimessages.Answer(r, guards.CurrentProperty(r), staffAccess(r), nil, nil)
}

func staffAccess(r *web.Request) aiassistant.ThreadAccess {
	return aiassistant.ThreadAccess{Place: models.AIPlaceStaff, UserID: &models.CurrentUser(r).ID}
}
