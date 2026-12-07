package access

import (
	"context"
	"errors"
	"slices"

	"go.laravel.com/db"

	"app/actions/core"
	"app/models"
)

var ErrTaxNotFound = errors.New("Choose taxes from this property's tax list.")

// UnitRevenueCodes share one tax list: nights, no-shows, cancellations, late checkouts and early departures.
var UnitRevenueCodes = []string{"unit_revenue", "no_show_revenue", "cancellation_revenue", "late_checkout_revenue", "early_departure_revenue"}

// syncCodeTaxes makes taxIDs the full tax list of each code. The caller holds the transaction.
func syncCodeTaxes(ctx context.Context, propertyID int64, codeIDs, taxIDs []int64) error {
	taxIDs = slices.Compact(slices.Sorted(slices.Values(taxIDs)))
	if taxIDs == nil {
		taxIDs = []int64{} // nil binds as NULL, and "not (tax_id = any(NULL))" would delete nothing
	}
	found, err := db.SelectOne[int](ctx, "select count(*) from taxes where property_id = ? and id = any(?)", propertyID, taxIDs)
	if err != nil {
		return err
	}
	if found != len(taxIDs) {
		return ErrTaxNotFound
	}
	if _, err := db.Exec(ctx, "delete from tax_transaction_codes where transaction_code_id = any(?) and not (tax_id = any(?))", codeIDs, taxIDs); err != nil {
		return err
	}
	_, err = db.Exec(ctx, `insert into tax_transaction_codes (tax_id, transaction_code_id)
		select t, c from unnest(?::bigint[]) t, unnest(?::bigint[]) c on conflict do nothing`, taxIDs, codeIDs)
	return err
}

// CodeTaxIDs returns the tax ids linked to each code of the property.
func CodeTaxIDs(ctx context.Context, propertyID int64) (map[int64][]int64, error) {
	type link struct {
		CodeID int64 `db:"transaction_code_id"`
		TaxID  int64 `db:"tax_id"`
	}
	rows, err := db.Select[link](ctx, `select l.transaction_code_id, l.tax_id from tax_transaction_codes l
		join taxes t on t.id = l.tax_id where t.property_id = ? order by l.tax_id`, propertyID)
	out := map[int64][]int64{}
	for _, row := range rows {
		out[row.CodeID] = append(out[row.CodeID], row.TaxID)
	}
	return out, err
}

// UnitRevenueTaxIDs returns the taxes on unit revenue, which every unit revenue code shares.
func UnitRevenueTaxIDs(ctx context.Context, propertyID int64) ([]int64, error) {
	return db.Select[int64](ctx, `select l.tax_id from tax_transaction_codes l join transaction_codes c on c.id = l.transaction_code_id
		where c.property_id = ? and c.system_key = 'unit_revenue' order by l.tax_id`, propertyID)
}

// SetChargeItemTaxes makes taxIDs the taxes of the item's code.
func SetChargeItemTaxes(ctx context.Context, prop *models.Property, actor *models.User, itemID int64, taxIDs []int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		item, err := db.SelectOne[models.ChargeItem](ctx, "select * from charge_items where id = ? and property_id = ? for update", itemID, prop.ID)
		if err != nil {
			return err
		}
		if err := syncCodeTaxes(ctx, prop.ID, []int64{item.TransactionCodeID}, taxIDs); err != nil {
			return err
		}
		return core.LogActivity(ctx, &prop.ID, actor, "charge_item.taxes_updated", "charge_item", item.ID, map[string]any{"tax_ids": taxIDs})
	})
}

// SetUnitRevenueTaxes links the same taxes to every unit revenue code.
func SetUnitRevenueTaxes(ctx context.Context, prop *models.Property, actor *models.User, taxIDs []int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		codeIDs, err := db.Select[int64](ctx, "select id from transaction_codes where property_id = ? and system_key = any(?) order by id for update",
			prop.ID, UnitRevenueCodes)
		if err != nil {
			return err
		}
		if err := syncCodeTaxes(ctx, prop.ID, codeIDs, taxIDs); err != nil {
			return err
		}
		return core.LogActivity(ctx, &prop.ID, actor, "unit_revenue.taxes_updated", "property", prop.ID, map[string]any{"tax_ids": taxIDs})
	})
}
