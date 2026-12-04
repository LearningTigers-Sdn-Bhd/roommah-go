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

type auditStepRow struct {
	Step           string `json:"step"`
	Status         string `json:"status"`
	ProcessedCount int    `json:"processedCount"`
	FailedCount    int    `json:"failedCount"`
}

type auditExceptionRow struct {
	ID      int64  `json:"id"`
	Step    string `json:"step"`
	StayID  *int64 `json:"stayId"`
	Type    string `json:"type"`
	Message string `json:"message"`
}

type auditHistoryRow struct {
	ID             int64               `json:"id"`
	Date           string              `json:"date"`
	Trigger        string              `json:"trigger"`
	Status         string              `json:"status"`
	Forced         bool                `json:"forced"`
	ForceReason    string              `json:"forceReason"`
	ExceptionCount int                 `json:"exceptionCount"`
	Steps          []auditStepRow      `json:"steps"`
	Exceptions     []auditExceptionRow `json:"exceptions"`
}

func Index(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	readiness, err := actions.BuildAuditReadiness(r, prop)
	if err != nil {
		return web.Fail(err)
	}

	audits, err := model.Query[models.NightAudit]().
		WhereEq("property_id", prop.ID).
		With("business_date", "steps", "exceptions").
		OrderByDesc("id").
		Limit(20).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("NightAudit/Index", inertia.Props{
		"businessDate": prop.BusinessDate.String(),
		"canForce":     appmiddleware.HasPermission(r, models.PermNightAuditForce),
		"readiness":    readiness,
		"audits":       mapAuditHistory(audits),
		"urls": map[string]string{
			"run": fmt.Sprintf("/p/%s/night-audit", prop.Code),
		},
	})
}

func mapAuditHistory(audits []models.NightAudit) []auditHistoryRow {
	rows := make([]auditHistoryRow, 0, len(audits))
	for _, a := range audits {
		dateStr, reason := "", ""
		if a.BusinessDate != nil {
			dateStr = a.BusinessDate.Date.String()
		}
		if a.ForceReason != nil {
			reason = *a.ForceReason
		}
		steps := make([]auditStepRow, 0, len(a.Steps))
		for _, s := range a.Steps {
			steps = append(steps, auditStepRow{
				Step: s.Step, Status: string(s.Status),
				ProcessedCount: s.ProcessedCount, FailedCount: s.FailedCount,
			})
		}
		exRows := make([]auditExceptionRow, 0, len(a.Exceptions))
		for _, ex := range a.Exceptions {
			exRows = append(exRows, auditExceptionRow{
				ID: ex.ID, Step: ex.Step, StayID: ex.StayID, Type: ex.Type, Message: ex.Message,
			})
		}
		rows = append(rows, auditHistoryRow{
			ID: a.ID, Date: dateStr, Trigger: string(a.Trigger), Status: string(a.Status),
			Forced: a.Forced, ForceReason: reason, ExceptionCount: len(a.Exceptions),
			Steps: steps, Exceptions: exRows,
		})
	}
	return rows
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
		case errors.Is(err, actions.ErrAuditAlreadyRunning),
			errors.Is(err, actions.ErrBusinessDateNotOver),
			errors.Is(err, actions.ErrBlockedByReadiness):
			return web.Invalid("night_audit", err.Error())
		default:
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Closed %s (%d posted, %d exceptions). Business date is now %s.",
		res.ClosedDate.String(), res.PostedCount, res.ExceptionCount, res.NextDate.String()))
	return web.Redirect(fmt.Sprintf("/p/%s/night-audit", prop.Code))
}
