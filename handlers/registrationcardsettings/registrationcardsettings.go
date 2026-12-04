package registrationcardsettings

import (
	"errors"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

type TermsForm struct {
	Title          string `json:"title"`
	Body           string `json:"body"`
	ChecklistLines string `json:"checklist_lines"`
}

func (f *TermsForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
		rule.Field(&f.Body, rule.Required, rule.Max(5000)),
		rule.Field(&f.ChecklistLines, rule.Required, rule.Max(3000)),
	)
}

func Edit(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	active, err := actions.ActiveRegistrationTerms(r, prop)
	if err != nil {
		return web.Fail(err)
	}

	lines := make([]string, len(active.Items))
	for i, item := range active.Items {
		lines[i] = item.Label
	}

	return inertia.Render("Settings/RegistrationCard", inertia.Props{
		"terms":          active.Terms,
		"checklistLines": strings.Join(lines, "\n"),
		"updateUrl":      "/p/" + prop.Code + "/settings/registration-card",
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[TermsForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := appmiddleware.CurrentProperty(r)
	items := strings.Split(strings.ReplaceAll(form.ChecklistLines, "\r\n", "\n"), "\n")

	if _, err := actions.SaveRegistrationTerms(r, prop, models.CurrentUser(r), form.Title, form.Body, items); err != nil {
		if errors.Is(err, actions.ErrTermsEmpty) {
			return web.Invalid("checklist_lines", err.Error())
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Registration card terms updated.")
	return web.Redirect("/p/" + prop.Code + "/settings/registration-card")
}
