package adminotachecklists

import (
	"errors"
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/channels"
	"app/handlers/settings/otachecklists"
	"app/models"
)

func Edit(r *web.Request) *web.Response {
	prop, err := property(r)
	if err != nil {
		return web.Fail(err)
	}
	return otachecklists.Render(r, &prop, true)
}

func Update(r *web.Request) *web.Response {
	prop, err := property(r)
	if err != nil {
		return web.Fail(err)
	}
	err = channels.VerifyOTAChecklist(r, &prop, models.CurrentUser(r), r.PathValue("ota"))
	if errors.Is(err, channels.ErrOTAConnectionStatus) {
		return web.Invalid("status", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/admin/properties/" + prop.Code + "/ota-checklist")
}

func property(r *web.Request) (models.Property, error) {
	return model.Query[models.Property]().WhereEq("code", strings.ToUpper(strings.TrimSpace(r.PathValue("code")))).First(r)
}
