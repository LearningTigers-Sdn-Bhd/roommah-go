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

	"app/actions/inventory"
	"app/actions/ledger"
	"app/guards"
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
	ID                 int64  `json:"id"`
	Step               string `json:"step"`
	StayID             *int64 `json:"stayId"`
	Type               string `json:"type"`
	Message            string `json:"message"`
	FixPricePreviewURL string `json:"fixPricePreviewUrl,omitempty"`
	FixPriceURL        string `json:"fixPriceUrl,omitempty"`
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
	prop := guards.CurrentProperty(r)
	readiness, err := ledger.BuildAuditReadiness(r, prop)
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
		"currency":     prop.Currency,
		"canForce":     guards.HasPermission(r, models.PermNightAuditForce),
		"readiness":    readiness,
		"audits":       mapAuditHistory(prop.Code, guards.HasPermission(r, models.PermReservationsManage), audits),
		"urls": map[string]string{
			"run": fmt.Sprintf("/p/%s/night-audit", prop.Code),
		},
	})
}

func mapAuditHistory(code string, canFix bool, audits []models.NightAudit) []auditHistoryRow {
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
			row := auditExceptionRow{
				ID: ex.ID, Step: ex.Step, StayID: ex.StayID, Type: ex.Type, Message: ex.Message,
			}
			if canFix && ex.Type == "room_charge" && ex.Message == inventory.ErrInclusionExceedsNightAmount.Error() && ex.ResolvedAt == nil {
				row.FixPricePreviewURL = fmt.Sprintf("/p/%s/night-audit/exceptions/%d/fix-price/preview", code, ex.ID)
				row.FixPriceURL = fmt.Sprintf("/p/%s/night-audit/exceptions/%d/fix-price", code, ex.ID)
			}
			exRows = append(exRows, row)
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
	prop := guards.CurrentProperty(r)
	form, err := r.Validate[StoreNightAudit]()
	if err != nil {
		return web.Fail(err)
	}

	if form.Forced && !guards.HasPermission(r, models.PermNightAuditForce) {
		return web.Abort(http.StatusForbidden)
	}

	res, err := ledger.RunNightAudit(r, prop, models.CurrentUser(r), models.AuditTriggerManual, form.Forced, form.ForceReason)
	if err != nil {
		switch {
		case errors.Is(err, ledger.ErrForceReasonRequired):
			return web.Invalid("force_reason", err.Error())
		case errors.Is(err, ledger.ErrAuditAlreadyRunning),
			errors.Is(err, ledger.ErrBusinessDateNotOver),
			errors.Is(err, ledger.ErrBlockedByReadiness):
			return web.Invalid("night_audit", err.Error())
		default:
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Closed %s (%d posted, %d exceptions). Business date is now %s.",
		res.ClosedDate.String(), res.PostedCount, res.ExceptionCount, res.NextDate.String()))
	return web.Redirect(fmt.Sprintf("/p/%s/night-audit", prop.Code))
}
