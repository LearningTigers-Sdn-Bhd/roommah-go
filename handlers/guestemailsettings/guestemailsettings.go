package guestemailsettings

import (
	"errors"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

type UpdateTemplateForm struct {
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

func (f *UpdateTemplateForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Subject, rule.Required, rule.Max(200)),
		rule.Field(&f.Body, rule.Required, rule.Max(4000)),
	)
}

func Index(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	templates, err := actions.ListGuestEmailTemplates(r, prop)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Settings/Emails", inertia.Props{
		"templates":    templates,
		"placeholders": models.GuestEmailPlaceholders(),
		"baseUrl":      "/p/" + prop.Code,
	})
}

func Update(r *web.Request) *web.Response {
	kind := models.GuestEmailKind(r.PathValue("kind"))
	if !models.IsValidGuestEmailKind(kind) {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[UpdateTemplateForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := appmiddleware.CurrentProperty(r)

	if err := actions.SaveGuestEmailTemplate(r, prop, models.CurrentUser(r), kind, form.Subject, form.Body); err != nil {
		if errors.Is(err, actions.ErrUnknownPlaceholder) {
			return web.Invalid("body", err.Error())
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", kind.Label()+" template saved.")
	return web.Redirect("/p/" + prop.Code + "/settings/emails")
}

func Destroy(r *web.Request) *web.Response {
	kind := models.GuestEmailKind(r.PathValue("kind"))
	if !models.IsValidGuestEmailKind(kind) {
		return web.Abort(http.StatusNotFound)
	}
	prop := appmiddleware.CurrentProperty(r)

	if err := actions.ResetGuestEmailTemplate(r, prop, models.CurrentUser(r), kind); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", kind.Label()+" template reset to default.")
	return web.Redirect("/p/" + prop.Code + "/settings/emails")
}
