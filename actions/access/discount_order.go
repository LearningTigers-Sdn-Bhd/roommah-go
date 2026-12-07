package access

import (
	"context"
	"slices"

	"go.laravel.com/db"

	"app/actions/core"
	"app/models"
)

func ReorderDiscounts(ctx context.Context, propertyID int64, actor *models.User, order []int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := lockCatalogueProperty(ctx, propertyID); err != nil {
			return err
		}
		current, err := db.Select[int64](ctx, `select id from discounts where property_id = ? and active order by position, id`, propertyID)
		if err != nil || slices.Equal(current, order) {
			return err
		}
		sorted := slices.Clone(order)
		slices.Sort(sorted)
		slices.Sort(current)
		if !slices.Equal(current, sorted) {
			return ErrDiscountOrder
		}
		for position, id := range order {
			if _, err := db.Exec(ctx, `update discounts set position = ? where property_id = ? and id = ?`, position+1, propertyID, id); err != nil {
				return err
			}
		}
		return core.LogActivity(ctx, &propertyID, actor, "discount.reordered", "property", propertyID, map[string]any{"order": order})
	})
}

func lockCatalogueProperty(ctx context.Context, propertyID int64) error {
	_, err := db.SelectOne[int64](ctx, `select id from properties where id = ? for update`, propertyID)
	return err
}

func nextDiscountPosition(ctx context.Context, propertyID int64) (int, error) {
	return db.SelectOne[int](ctx, `select coalesce(max(position), 0) + 1 from discounts where property_id = ? and active`, propertyID)
}

func seedStarterDiscount(ctx context.Context, propertyID int64, code models.TransactionCode) error {
	_, err := db.Exec(ctx, `
		insert into discounts (property_id, transaction_code_id, type, allow_override, scope, position, active)
		select ?, ?, 'open', true, 'all_charges', coalesce(max(position), 0) + 1, ?
		from discounts where property_id = ? and active
		on conflict (transaction_code_id) do nothing`, propertyID, code.ID, code.Active, propertyID)
	return err
}
