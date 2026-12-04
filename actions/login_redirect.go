package actions

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func RedirectAfterLogin(r *web.Request, user *models.User) *web.Response {
	if user.IsAdmin {
		return auth.RedirectIntended("/admin/settings")
	}

	if user.LastPropertyID != nil {
		if prop, err := model.Find[models.Property](r, *user.LastPropertyID); err == nil {
			return auth.RedirectIntended("/p/" + prop.Code + "/stays")
		}
	}
	if user.PropertyID != nil {
		if prop, err := model.Find[models.Property](r, *user.PropertyID); err == nil {
			return auth.RedirectIntended("/p/" + prop.Code + "/stays")
		}
	}

	return auth.RedirectIntended("/")
}
