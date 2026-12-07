package access

import (
	"context"
	"errors"
	"slices"

	"go.laravel.com/db"

	"app/actions/core"
	"app/models"
)

var ErrBankAccountOrder = errors.New("the bank accounts changed, reload the page and try again")

func ReorderBankAccounts(ctx context.Context, propertyID int64, actor *models.User, order []int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := lockCatalogueProperty(ctx, propertyID); err != nil {
			return err
		}
		current, err := db.Select[int64](ctx, `select id from property_bank_accounts where property_id = ? and active and deleted_at is null order by position, id`, propertyID)
		if err != nil || slices.Equal(current, order) {
			return err
		}
		sorted := slices.Clone(order)
		slices.Sort(sorted)
		slices.Sort(current)
		if !slices.Equal(current, sorted) {
			return ErrBankAccountOrder
		}
		for i, id := range order {
			if _, err := db.Exec(ctx, `update property_bank_accounts set position = ? where id = ? and property_id = ?`, i+1, id, propertyID); err != nil {
				return err
			}
		}
		return core.LogActivity(ctx, &propertyID, actor, "bank_account.reordered", "property", propertyID, map[string]any{"order": order})
	})
}
