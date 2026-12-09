package aiassistant

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
	"app/notifications"
)

func warnCapNearlyReachedTx(ctx context.Context, propertyID int64, now time.Time) error {
	if _, err := core.EnsurePropertySettings(ctx, propertyID); err != nil {
		return err
	}
	// Serialize warnings and cap changes for this property before reading the month's spend.
	setting, err := model.Query[models.PropertySetting]().WhereEq("property_id", propertyID).LockForUpdate().First(ctx)
	if err != nil || setting.AIMonthlyCapMicros == nil {
		return err
	}
	startUTC, _, _, err := monthBounds(now, &setting, "")
	if err != nil {
		return err
	}
	if setting.AICapWarnedAt != nil && !setting.AICapWarnedAt.Before(startUTC) {
		return nil
	}
	spent, err := usageMicros(ctx, &setting, now)
	cap := *setting.AIMonthlyCapMicros
	if err != nil || spent < cap-cap/5 {
		return err
	}
	if err := model.Update(ctx, &setting, db.Values{"ai_cap_warned_at": &now}); err != nil {
		return err
	}
	prop, err := model.Find[models.Property](ctx, propertyID)
	if err != nil {
		return err
	}
	return notifyNearCap(ctx, &prop, spent, cap)
}

func notifyNearCap(ctx context.Context, prop *models.Property, spentMicros, capMicros int64) error {
	recipients, err := core.ActiveStaffWithPermission(ctx, prop.ID, models.PermSettingsManage, nil)
	if err != nil || len(recipients) == 0 {
		return err
	}
	spentUSD := MicrosToUSD(spentMicros)
	capUSD := MicrosToUSD(capMicros)
	payload := notifications.StaffEventPayload{
		PropertyName: prop.Name,
		Title:        "AI assistant monthly cap nearly reached",
		Body:         fmt.Sprintf("Estimated spend this month reached US$ %s of your US$ %s cap.", spentUSD, capUSD),
		ActionLabel:  "View AI usage",
		ActionURL:    "/p/" + prop.Code + "/settings/ai-assistant/usage",
	}
	return core.DispatchStaffNotification(ctx, prop.ID, nil, nil, models.NotifAICapNearlyReached, recipients, payload, notifications.AICapNearlyReached{
		SpentUSD:          spentUSD,
		CapUSD:            capUSD,
		StaffEventPayload: payload,
	})
}
