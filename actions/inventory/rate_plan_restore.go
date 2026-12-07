package inventory

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

func RestoreRatePlan(ctx context.Context, prop *models.Property, actor *models.User, id int64) error {
	changed, err := db.TransactionValue(ctx, func(ctx context.Context) (bool, error) {
		if err := lockRatePlanCatalogue(ctx, prop.ID); err != nil {
			return false, err
		}
		plan, err := lockRatePlan(ctx, prop.ID, id)
		if err != nil || !plan.IsArchived() {
			return false, err
		}
		if err := validateRatePlanLinks(ctx, plan, "", nil); err != nil {
			return false, err
		}
		plan.Active, plan.ArchivedAt = true, nil
		if err := model.Save(ctx, &plan); err != nil {
			return false, err
		}
		return true, core.LogActivity(ctx, &prop.ID, actor, "rate_plan.restored", "rate_plan", id, nil)
	})
	if err == nil && changed {
		notifyRatePlanPrices(ctx, prop.ID, id)
	}
	return err
}
