package guestrequestupdates

import (
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/guestrequests"
	"app/actions/ledger"
	"app/guards"
	"app/models"
)

type form struct {
	Action   string  `json:"action"`
	Note     *string `json:"note"`
	Assigned *int64  `json:"assigned_to"`
}

func (f *form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Action, rule.Required), rule.Field(&f.Note, rule.Max(500)), rule.Field(&f.Assigned, rule.Min(1)))
}

func Update(r *web.Request) *web.Response {
	f, err := r.Validate[form]()
	if err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("request")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	p, actor := guards.CurrentProperty(r), models.CurrentUser(r)
	if f.Action == "assign" {
		if !guards.HasPermission(r, models.PermGuestRequestsManage) {
			return web.Abort(http.StatusForbidden)
		}
		err = guestrequests.Assign(r, p, actor, id, f.Assigned)
	} else {
		next, perm := transition(f.Action)
		if next == "" {
			return web.Invalid("action", "Choose a request action.")
		}
		if !guards.HasPermission(r, perm) {
			return web.Abort(http.StatusForbidden)
		}
		err = guestrequests.Transition(r, p, actor, id, next, f.Note)
	}
	if err != nil {
		return updateError(err)
	}
	inertia.Flash(r, "toast", "Request updated.")
	return web.Redirect("/p/" + p.Code + "/requests")
}

func transition(action string) (models.GuestRequestStatus, models.Permission) {
	switch action {
	case "start":
		return models.GuestRequestInProgress, models.PermGuestRequestsResolve
	case "resolve":
		return models.GuestRequestResolved, models.PermGuestRequestsResolve
	case "cancel":
		return models.GuestRequestCancelled, models.PermGuestRequestsManage
	case "reopen":
		return models.GuestRequestOpen, models.PermGuestRequestsManage
	default:
		return "", ""
	}
}

func updateError(err error) *web.Response {
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	for _, expected := range []error{guestrequests.ErrTransition, guestrequests.ErrAssignee, guestrequests.ErrNoteTooLong,
		guestrequests.ErrReason, guestrequests.ErrResolutionClosed, ledger.ErrBusinessDateClosed, ledger.ErrBusinessDateAuditing} {
		if errors.Is(err, expected) {
			return web.Invalid("action", err.Error())
		}
	}
	return web.Fail(err)
}
