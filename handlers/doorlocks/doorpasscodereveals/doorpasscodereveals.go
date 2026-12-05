package doorpasscodereveals

import (
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/actions/doorlocks"
	"app/guards"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	passcodeID, err := r.PathInt("passcode")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	plain, err := doorlocks.RevealDoorPasscode(r, prop, models.CurrentUser(r), new(stayID), passcodeID)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, doorlocks.ErrPasscodeNotReady) {
			return web.JSON(map[string]string{"error": err.Error()}).WithStatus(http.StatusUnprocessableEntity)
		}
		return web.Fail(err)
	}
	return web.JSON(map[string]string{"code": plain})
}
