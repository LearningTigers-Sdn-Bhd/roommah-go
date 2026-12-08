package inventory

import (
	"context"

	"go.laravel.com/db"

	"app/models"
)

type StaffRatePlanOption struct {
	models.RatePlan
	UnitTypeIDs []int64 `json:"unit_type_ids"`
}

func StaffRatePlanOptions(ctx context.Context, propertyID int64, includeArchived bool) ([]StaffRatePlanOption, error) {
	return db.Select[StaffRatePlanOption](ctx, `
		select rp.*, array(select link.unit_type_id from rate_plan_unit_types link
			where link.rate_plan_id = rp.id
			union select rp.unit_type_id) as unit_type_ids
		from rate_plans rp
		where rp.property_id = ? and (? or rp.active and rp.archived_at is null)
		order by rp.position, rp.id
	`, propertyID, includeArchived)
}
