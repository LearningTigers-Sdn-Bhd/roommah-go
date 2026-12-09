package nightaudits

import (
	"fmt"

	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/models"
)

type readinessRow struct {
	ledger.AuditReadinessItem
	FixURL             string                   `json:"fixUrl,omitempty"`
	FixKind            ledger.AuditReadinessFix `json:"fixKind,omitempty"`
	NoShowFee          string                   `json:"noShowFee,omitempty"`
	DismissURL         string                   `json:"dismissUrl,omitempty"`
	RetryURL           string                   `json:"retryUrl,omitempty"`
	FixPriceURL        string                   `json:"fixPriceUrl,omitempty"`
	FixPricePreviewURL string                   `json:"fixPricePreviewUrl,omitempty"`
}

type readinessReport struct {
	ledger.AuditReadinessReport
	Blockers []readinessRow `json:"blockers"`
	Warnings []readinessRow `json:"warnings"`
}

func readinessActions(r *web.Request, prop *models.Property, report ledger.AuditReadinessReport) (readinessReport, error) {
	blockers, err := mapReadinessRows(r, prop, report.Blockers, report.Status)
	if err != nil {
		return readinessReport{}, err
	}
	warnings, err := mapReadinessRows(r, prop, report.Warnings, report.Status)
	return readinessReport{report, blockers, warnings}, err
}

func mapReadinessRows(r *web.Request, prop *models.Property, items []ledger.AuditReadinessItem, status string) ([]readinessRow, error) {
	canFix := guards.HasPermission(r, models.PermReservationsManage) && status != "auditing_running" && status != "auditing_failed"
	canOpenStay := guards.HasPermission(r, models.PermReservationsView)
	canOpenEvent := guards.HasPermission(r, models.PermEventsView)
	out := make([]readinessRow, 0, len(items))
	for _, item := range items {
		if (item.StayID != nil && !canOpenStay) || (item.StayID == nil && !canOpenEvent) {
			item.StayURL, item.FolioURL = "", ""
		}
		row := readinessRow{AuditReadinessItem: item}
		if item.ExceptionID != 0 {
			row = exceptionActions(prop.Code, row, canFix)
		}
		if canFix && item.Fix != "" && item.StayID != nil {
			row.FixKind = item.Fix
			row.FixURL = fmt.Sprintf("/p/%s/night-audit/stays/%d/fixes", prop.Code, *item.StayID)
			if item.Fix == ledger.AuditFixNoShow {
				fee, err := ledger.StayNoShowFee(r, prop.ID, *item.StayID)
				if err != nil {
					return nil, err
				}
				row.NoShowFee = fee.Round(2).String()
			}
		}
		out = append(out, row)
	}
	return out, nil
}

func exceptionActions(code string, row readinessRow, canFix bool) readinessRow {
	base := fmt.Sprintf("/p/%s/night-audit/exceptions/%d", code, row.ExceptionID)
	row.DismissURL = base + "/dismiss"
	if canFix {
		switch row.ExceptionAction {
		case ledger.AuditExceptionRetry:
			row.RetryURL = base + "/retry"
		case ledger.AuditExceptionReprice:
			row.FixPriceURL, row.FixPricePreviewURL = base+"/fix-price", base+"/fix-price/preview"
		}
	}
	return row
}
