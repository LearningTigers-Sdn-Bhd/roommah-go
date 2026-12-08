package agentpaymentreleases

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/access"
	"app/actions/ledger"
	"app/guards"
	"app/models"
)

type releaseForm struct {
	Reason string `json:"reason"`
}

func (f *releaseForm) Rules() validation.Rules {
	f.Reason = strings.TrimSpace(f.Reason)
	return validation.For(f, rule.Field(&f.Reason, rule.Required, rule.Max(500)))
}

func Store(r *web.Request) *web.Response {
	groupID, err := r.PathInt("group")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[releaseForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	err = ledger.ReleaseOverdueAgentUnits(r, prop, models.CurrentUser(r), groupID, form.Reason)
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, ledger.ErrAgentBookingCannotRelease), errors.Is(err, ledger.ErrFolioNotOpen),
		errors.Is(err, ledger.ErrBusinessDateClosed), errors.Is(err, ledger.ErrBusinessDateAuditing),
		errors.Is(err, access.ErrInclusiveTaxExceedsAmount):
		return web.Invalid("release", err.Error())
	case err != nil:
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Confirmed units released.")
	return web.Redirect("/p/" + prop.Code + "/reports/agent-payments")
}
