package housekeeping

import (
	"context"

	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

func recordRoomWebhook(ctx context.Context, propertyID int64, task models.CleaningTask, kind models.WebhookEvent) error {
	return core.SnapshotWebhook(ctx, propertyID, kind, func(ctx context.Context) (any, error) {
		unit, err := model.Query[models.Unit]().WhereEq("property_id", propertyID).WhereEq("id", task.UnitID).First(ctx)
		if err != nil {
			return nil, err
		}
		return map[string]any{"room": map[string]any{
			"id": unit.ID, "name": unit.Name, "unit_type_id": unit.UnitTypeID, "housekeeping_status": unit.HousekeepingStatus,
			"needs_maintenance": task.NeedsMaintenance, "remark": task.Remark,
		}}, nil
	})
}
