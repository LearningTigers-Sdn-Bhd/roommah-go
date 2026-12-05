package admingolivedecisions

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/actions/onboarding"
	"app/models"
)

type Decision struct {
	ReviewID int64                 `json:"review_id"`
	Decision models.GoLiveDecision `json:"decision"`
	Reason   string                `json:"reason"`
}

func (f *Decision) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ReviewID, rule.Required, rule.Min(1)),
		rule.Field(&f.Decision, rule.Required, rule.In("approved", "rejected")),
		rule.Field(&f.Reason, rule.Max(2000)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Decision]()
	if err != nil {
		return web.Fail(err)
	}
	err = onboarding.ReviewGoLive(r, strings.ToUpper(r.PathValue("code")), models.CurrentUser(r), form.ReviewID, form.Decision, form.Reason)
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, onboarding.ErrGoLiveReviewForbidden):
		return web.Abort(http.StatusForbidden)
	case errors.Is(err, onboarding.ErrGoLiveReasonRequired):
		return web.Invalid("reason", err.Error())
	case errors.Is(err, onboarding.ErrGoLiveNotReady), errors.Is(err, onboarding.ErrGoLiveNotPending),
		errors.Is(err, onboarding.ErrGoLiveDateConflict), errors.Is(err, ledger.ErrBusinessDateClosed), errors.Is(err, ledger.ErrBusinessDateAuditing):
		return web.Invalid("review_id", err.Error())
	case err != nil:
		return web.Fail(err)
	}

	message := "Property approved. The owner has been notified."
	if form.Decision == models.GoLiveRejected {
		message = "Property sent back. The owner has been notified."
	}
	inertia.Flash(r, "toast", message)
	return web.RedirectRoute("admin.properties.index")
}
