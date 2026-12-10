package otachecklists

import (
	"app/handlers/admin/adminproperties"
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/channels"
	"app/guards"
	"app/models"
)

type updateForm struct {
	Status models.OTAChecklistStatus `json:"status"`
	Notes  *string                   `json:"notes"`
}

func (f *updateForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.Required, rule.In(models.OTARequested, models.OTAHostConnected)),
		rule.Field(&f.Notes, rule.Max(500)),
	)
}

func Edit(r *web.Request) *web.Response { return Render(r, guards.CurrentProperty(r), false) }

func Render(r *web.Request, prop *models.Property, admin bool) *web.Response {
	items, err := channels.OTAChecklist(r, prop.ID)
	if err != nil {
		return web.Fail(err)
	}
	options := make([]models.EnumOption, 0)
	for _, ota := range models.SupportedChannelOTAs() {
		options = append(options, models.EnumOption{Value: ota.Code, Label: ota.Name})
	}
	props := inertia.Props{"property": prop, "items": items, "options": options, "admin": admin}
	if admin {
		shell, err := adminproperties.BuildShell(r, prop)
		if err != nil {
			return web.Fail(err)
		}
		props["shell"] = shell
	}
	return inertia.Render("Settings/OTAChecklist", props)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[updateForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	err = channels.UpdateOTAChecklist(r, prop, models.CurrentUser(r), r.PathValue("ota"), form.Status, form.Notes)
	if errors.Is(err, channels.ErrOTAAlreadyVerified) {
		return web.Invalid("status", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/p/" + prop.Code + "/settings/ota-checklist")
}
