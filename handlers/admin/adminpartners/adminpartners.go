package adminpartners

import (
	"errors"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/platform"
	"app/mails"
	"app/models"
)

type invitation struct {
	Name   string `json:"name"`
	Prefix string `json:"prefix" transform:"uppercase"`
	Email  string `json:"email" transform:"lowercase"`
}

func (f *invitation) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(200)),
		rule.Field(&f.Prefix, rule.Required, rule.Regex("^[A-Z]{2}$")),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
	)
}

func Index(r *web.Request) *web.Response {
	partners, err := model.Query[models.Partner]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Admin/Partners", inertia.Props{"partners": partners})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[invitation]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Prefix == "RM" {
		return web.Invalid("prefix", "RM is reserved for direct properties.")
	}
	partner, token, err := platform.InvitePartner(r, models.CurrentUser(r), form.Name, form.Prefix, form.Email)
	if errors.Is(err, platform.ErrPartnerEmailInUse) {
		return web.Invalid("email", err.Error())
	}
	if db.IsUniqueViolation(err) {
		return web.Invalid("prefix", "This prefix is already in use. Choose another one.")
	}
	if err != nil {
		return web.Fail(err)
	}
	message := mails.PartnerInvitation{PartnerName: partner.Name, AcceptURL: urls.To(r, "/partner-invitations/"+token)}
	if err := mail.To(mail.Addr(form.Email, form.Name)).Queue(r, message); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Partner invitation sent.")
	return web.Redirect("/admin/partners")
}

func Update(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("partner"), 10, 64)
	if err != nil {
		return web.Abort(404)
	}
	form, err := r.Bind[struct {
		Allowed bool `json:"allowed"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	if err := platform.UpdatePartner(r, models.CurrentUser(r), id, form.Allowed); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/admin/partners")
}
