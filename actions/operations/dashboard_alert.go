package operations

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/actions/ledger"
	"app/models"
)

type DashboardAlert struct {
	Tone    string `json:"tone"`
	Message string `json:"message"`
	URL     string `json:"url"`
}

func BuildDashboardAlert(ctx context.Context, prop *models.Property) (*DashboardAlert, error) {
	readiness, err := ledger.BuildAuditReadiness(ctx, prop)
	if err != nil {
		return nil, err
	}
	return buildDashboardAlert(ctx, prop, readiness), nil
}

func buildDashboardAlert(ctx context.Context, prop *models.Property, readiness ledger.AuditReadinessReport) *DashboardAlert {
	auditURL := "/p/" + prop.Code + "/night-audit"
	if readiness.Status == "auditing_failed" {
		return &DashboardAlert{
			Tone:    "danger",
			Message: fmt.Sprintf("Night audit for %s did not finish. The business date did not change.", readiness.BusinessDate),
			URL:     auditURL,
		}
	}
	if readiness.BlockerCount > 0 {
		return &DashboardAlert{
			Tone:    "warning",
			Message: fmt.Sprintf("Night audit for %s has %d blocker(s) to resolve before closing.", readiness.BusinessDate, readiness.BlockerCount),
			URL:     auditURL,
		}
	}
	if behind, days := businessDateBehindLocal(ctx, prop); behind && days > 1 {
		return &DashboardAlert{
			Tone:    "warning",
			Message: fmt.Sprintf("Business date is %s (%d days behind). Run the night audit to catch up.", prop.BusinessDate.String(), days),
			URL:     auditURL,
		}
	}
	return nil
}

func businessDateBehindLocal(ctx context.Context, prop *models.Property) (bool, int) {
	tz, err := db.SelectOne[string](ctx, "select time_zone from property_settings where property_id = ?", prop.ID)
	if err != nil || tz == "" {
		tz = "Asia/Kuala_Lumpur"
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return false, 0
	}
	today := date.TodayIn(ctx, loc)
	if prop.BusinessDate.Before(today) {
		return true, prop.BusinessDate.DaysUntil(today)
	}
	return false, 0
}
