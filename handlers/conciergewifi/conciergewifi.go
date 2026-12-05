package conciergewifi

import (
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

type WifiForm struct {
	SSID          string  `json:"ssid"`
	Password      *string `json:"password"`
	ClearPassword bool    `json:"clear_password"`
	Note          *string `json:"note"`
	IsMain        bool    `json:"is_main"`
	IsActive      bool    `json:"is_active"`
}

func (f *WifiForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SSID, rule.Required, rule.Max(100)),
		rule.Field(&f.Password, rule.Max(128)),
		rule.Field(&f.Note, rule.Max(255)),
	)
}

func Store(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	form, err := r.Validate[WifiForm]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := actions.CreateWifiNetwork(r, prop, models.CurrentUser(r), actions.WifiNetworkInput{
		SSID:     form.SSID,
		Password: form.Password,
		Note:     form.Note,
		IsMain:   form.IsMain,
		IsActive: form.IsActive,
	}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Wi-Fi network added.")
	return web.Redirect(fmt.Sprintf("/p/%s/settings/concierge", prop.Code))
}

func Update(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	id, err := r.PathInt("network")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[WifiForm]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := actions.UpdateWifiNetwork(r, prop, models.CurrentUser(r), id, actions.WifiNetworkInput{
		SSID:          form.SSID,
		Password:      form.Password,
		ClearPassword: form.ClearPassword,
		Note:          form.Note,
		IsMain:        form.IsMain,
		IsActive:      form.IsActive,
	}); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Wi-Fi network updated.")
	return web.Redirect(fmt.Sprintf("/p/%s/settings/concierge", prop.Code))
}

func Destroy(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	id, err := r.PathInt("network")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if err := actions.DeleteWifiNetwork(r, prop, models.CurrentUser(r), id); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Wi-Fi network removed.")
	return web.Redirect(fmt.Sprintf("/p/%s/settings/concierge", prop.Code))
}
