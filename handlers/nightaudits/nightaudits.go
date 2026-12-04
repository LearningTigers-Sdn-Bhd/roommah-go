package nightaudits

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

type StoreNightAudit struct {
	Forced      bool   `json:"forced"`
	ForceReason string `json:"force_reason"`
}

func (f *StoreNightAudit) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ForceReason, rule.Max(500)),
	)
}

type auditHistoryRow struct {
	ID             int64  `json:"id"`
	Date           string `json:"date"`
	Trigger        string `json:"trigger"`
	Status         string `json:"status"`
	Forced         bool   `json:"forced"`
	ForceReason    string `json:"forceReason"`
	ExceptionCount int    `json:"exceptionCount"`
}

func Index(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	audits, err := model.Query[models.NightAudit]().
		WhereEq("property_id", prop.ID).
		With("business_date", "exceptions").
		OrderByDesc("id").
		Limit(20).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	rows := make([]auditHistoryRow, 0, len(audits))
	for _, a := range audits {
		dateStr := ""
		if a.BusinessDate != nil {
			dateStr = a.BusinessDate.Date.String()
		}
		reason := ""
		if a.ForceReason != nil {
			reason = *a.ForceReason
		}
		rows = append(rows, auditHistoryRow{
			ID: a.ID, Date: dateStr, Trigger: string(a.Trigger), Status: string(a.Status),
			Forced: a.Forced, ForceReason: reason, ExceptionCount: len(a.Exceptions),
		})
	}

	return inertia.Render("NightAudit/Index", inertia.Props{
		"businessDate": prop.BusinessDate.String(),
		"canForce":     appmiddleware.HasPermission(r, models.PermNightAuditForce),
		"audits":       rows,
		"urls": map[string]string{
			"run": fmt.Sprintf("/p/%s/night-audit", prop.Code),
		},
	})
}

func Store(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	form, err := r.Validate[StoreNightAudit]()
	if err != nil {
		return web.Fail(err)
	}

	if form.Forced && !appmiddleware.HasPermission(r, models.PermNightAuditForce) {
		return web.Abort(http.StatusForbidden)
	}

	res, err := actions.RunNightAudit(r, prop, models.CurrentUser(r), models.AuditTriggerManual, form.Forced, form.ForceReason)
	if err != nil {
		switch {
		case errors.Is(err, actions.ErrForceReasonRequired):
			return web.Invalid("force_reason", err.Error())
		case errors.Is(err, actions.ErrAuditAlreadyRunning), errors.Is(err, actions.ErrBusinessDateNotOver):
			return web.Invalid("night_audit", err.Error())
		default:
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Closed %s (%d posted, %d exceptions). Business date is now %s.",
		res.ClosedDate.String(), res.PostedCount, res.ExceptionCount, res.NextDate.String()))
	return web.Redirect(fmt.Sprintf("/p/%s/night-audit", prop.Code))
}
