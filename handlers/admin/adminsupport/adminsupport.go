package adminsupport

import (
	"errors"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/access"
	"app/actions/platform"
	"app/models"
)

type StartSession struct {
	StaffID int64  `json:"staff_id"`
	Reason  string `json:"reason"`
}

func (f *StartSession) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.StaffID, rule.Required, rule.Min(1)), rule.Field(&f.Reason, rule.Required, rule.Max(240)))
}

func Create(r *web.Request) *web.Response {
	prop, err := findProperty(r)
	if err != nil {
		return web.Fail(err)
	}
	staff, err := platform.SupportTargets(r, prop.ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Admin/SupportAccess", inertia.Props{"property": prop, "staff": staff})
}

func Store(r *web.Request) *web.Response {
	prop, err := findProperty(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[StartSession]()
	if err != nil {
		return web.Fail(err)
	}
	admin := models.CurrentUser(r)
	session, err := platform.StartSupportSession(r, admin, &prop, form.StaffID, strings.TrimSpace(form.Reason))
	if errors.Is(err, platform.ErrSupportAlreadyActive) {
		return web.Invalid("reason", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	staff, err := platform.SupportUser(r, prop.ID, session.StaffID)
	if err != nil {
		return web.Fail(err)
	}
	r.Session().Regenerate()
	r.Session().Put(platform.SupportSessionKey, session.ID)
	inertia.ClearHistory(r)
	return web.Redirect(access.PropertyLandingPath(r, &prop, &staff))
}

func Destroy(r *web.Request) *web.Response {
	id, ok := r.Session().Value[int64](platform.SupportSessionKey)
	if ok {
		if err := platform.EndSupportSession(r, id, models.CurrentUser(r).ID); err != nil {
			return web.Fail(err)
		}
		r.Session().Forget(platform.SupportSessionKey)
		r.Session().Regenerate()
		inertia.ClearHistory(r)
		if err := platform.QueueSupportSessionEmail(r, id); err != nil {
			return web.Fail(err)
		}
	}
	return web.Redirect("/admin")
}

func findProperty(r *web.Request) (models.Property, error) {
	return model.Query[models.Property]().WhereEq("code", strings.ToUpper(strings.TrimSpace(r.PathValue("code")))).First(r)
}
