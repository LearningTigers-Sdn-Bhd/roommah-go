package access

import (
	"context"
	"slices"

	"go.laravel.com/db"

	"app/actions/core"
	"app/models"
)

func DayUseTaxIDs(ctx context.Context, propertyID int64) ([]int64, error) {
	return db.Select[int64](ctx, `select l.tax_id from tax_transaction_codes l
		join transaction_codes c on c.id = l.transaction_code_id
		where c.property_id = ? and c.system_key = ? order by l.tax_id`, propertyID, models.DayUseRevenueKey)
}

func SetDayUseTaxes(ctx context.Context, prop *models.Property, actor *models.User, taxIDs []int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		codeID, err := db.SelectOne[int64](ctx, "select id from transaction_codes where property_id = ? and system_key = ? for update",
			prop.ID, models.DayUseRevenueKey)
		if err != nil {
			return err
		}
		current, err := DayUseTaxIDs(ctx, prop.ID)
		if err != nil {
			return err
		}
		ids := slices.Compact(slices.Sorted(slices.Values(taxIDs)))
		if slices.Equal(current, ids) {
			return nil
		}
		if err := syncCodeTaxes(ctx, prop.ID, []int64{codeID}, ids); err != nil {
			return err
		}
		return core.LogActivity(ctx, &prop.ID, actor, "day_use.taxes_updated", "property", prop.ID, map[string]any{"tax_ids": ids})
	})
}
