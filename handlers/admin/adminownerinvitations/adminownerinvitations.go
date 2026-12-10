package adminownerinvitations

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/access"
	"app/actions/onboarding"
	"app/models"
)

type OwnerInvitation struct {
	Email string `json:"email" transform:"lowercase"`
	Name  string `json:"name"`
}

func (f *OwnerInvitation) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)), rule.Field(&f.Name, rule.Max(200)))
}

func Create(r *web.Request) *web.Response {
	code := strings.ToUpper(r.PathValue("code"))
	prop, err := model.Query[models.Property]().WhereEq("code", code).First(r)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/InviteOwner", inertia.Props{
		"propertyName": prop.Name,
		"storeUrl":     "/admin/properties/" + prop.Code + "/owner-invitations",
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[OwnerInvitation]()
	if err != nil {
		return web.Fail(err)
	}

	err = onboarding.InviteFirstOwner(r, strings.ToUpper(r.PathValue("code")), models.CurrentUser(r), form.Email, strings.TrimSpace(form.Name))
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, access.ErrEmailAlreadyRegistered):
		return web.Invalid("email", "This email already has a Roommah account. Enter an email that is available for the first owner.")
	case errors.Is(err, onboarding.ErrPropertyHasOwner), errors.Is(err, onboarding.ErrOwnerInvitePending),
		errors.Is(err, onboarding.ErrPropertyInviteSuspended), errors.Is(err, access.ErrInvitationAlreadyOpen):
		return web.Invalid("email", err.Error())
	case err != nil:
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Owner invitation sent.")
	return web.RedirectRoute("admin.properties.index")
}
