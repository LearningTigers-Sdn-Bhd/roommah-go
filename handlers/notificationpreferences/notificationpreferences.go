package notificationpreferences

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

type UpdatePreferencesForm struct {
	Preferences []actions.PreferenceInput `json:"preferences"`
}

func Edit(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	prefs, err := actions.ListNotificationPreferences(r, prop, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Settings/Notifications", inertia.Props{
		"preferences": prefs,
		"baseUrl":     "/p/" + prop.Code,
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Bind[UpdatePreferencesForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := appmiddleware.CurrentProperty(r)
	if err := actions.SaveNotificationPreferences(r, prop, models.CurrentUser(r), form.Preferences); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Notification preferences saved.")
	return web.Redirect("/p/" + prop.Code + "/settings/notifications")
}
