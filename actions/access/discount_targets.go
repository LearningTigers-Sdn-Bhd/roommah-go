package access

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func validateDiscountTargets(ctx context.Context, propertyID int64, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	count, err := model.Query[models.TransactionCode]().WhereEq("property_id", propertyID).
		WhereEq("kind", models.TransactionCharge).WhereIn("id", ids).Count(ctx)
	if err == nil && count != len(ids) {
		return ErrDiscountTargets
	}
	return err
}

func discountTargetIDs(ctx context.Context, propertyID, discountID int64) ([]int64, error) {
	return db.Select[int64](ctx, `
		select target.transaction_code_id from discount_transaction_codes target
		join discounts d on d.id = target.discount_id
		where d.property_id = ? and d.id = ? order by target.transaction_code_id`, propertyID, discountID)
}

func insertDiscountTargets(ctx context.Context, discountID int64, ids []int64) error {
	for _, codeID := range ids {
		if _, err := db.Exec(ctx, `insert into discount_transaction_codes (discount_id, transaction_code_id) values (?, ?)`, discountID, codeID); err != nil {
			return err
		}
	}
	return nil
}

func replaceDiscountTargets(ctx context.Context, propertyID, discountID int64, ids []int64) error {
	if _, err := db.Exec(ctx, `delete from discount_transaction_codes t using discounts d
		where t.discount_id = d.id and d.property_id = ? and d.id = ?`, propertyID, discountID); err != nil {
		return err
	}
	return insertDiscountTargets(ctx, discountID, ids)
}
