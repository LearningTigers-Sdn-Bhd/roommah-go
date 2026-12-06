package adminpartnermoves

import (
	"errors"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/platform"
	"app/models"
)

type assignment struct {
	PartnerID *int64 `json:"partner_id"`
}

func Edit(r *web.Request) *web.Response {
	prop, err := loadProperty(r)
	if err != nil {
		return web.Fail(err)
	}
	partners, err := model.Query[models.Partner]().WhereEq("status", models.PartnerActive).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Admin/PartnerAssignment", inertia.Props{"property": prop, "partners": partners})
}

func Update(r *web.Request) *web.Response {
	prop, err := loadProperty(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[assignment]()
	if err != nil {
		return web.Fail(err)
	}
	if form.PartnerID != nil && *form.PartnerID == 0 {
		form.PartnerID = nil
	}
	moved, err := platform.MovePropertyToPartner(r, models.CurrentUser(r), prop.ID, form.PartnerID)
	if errors.Is(err, platform.ErrPartnerToPartner) {
		return web.Invalid("partner_id", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	if moved.Code != prop.Code {
		inertia.Flash(r, "toast", "Property moved. Its new code is "+moved.Code+".")
	}
	return web.Redirect("/admin/properties?search=" + moved.Code)
}

func loadProperty(r *web.Request) (models.Property, error) {
	return model.Query[models.Property]().WhereEq("code", strings.ToUpper(strings.TrimSpace(r.PathValue("code")))).First(r)
}
