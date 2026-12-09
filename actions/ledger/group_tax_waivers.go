package ledger

import (
	"context"
	"database/sql"
	"slices"

	"go.laravel.com/db"

	"app/models"
)

// WaiveGroupTax waives taxes for several stays of one reservation. Each stay gets the chosen taxes it does not have
// waived yet and that apply to its guest; a stay with none left is skipped. Any refusal rolls back every stay.
func WaiveGroupTax(ctx context.Context, prop *models.Property, actor *models.User, groupID int64, stayIDs []int64, input TaxWaiverInput) (int, error) {
	stayIDs = slices.Compact(slices.Sorted(slices.Values(stayIDs)))
	if len(stayIDs) == 0 {
		return 0, ErrStayNotWaivable
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (int, error) {
		if _, err := LockStayGroup(ctx, prop.ID, groupID); err != nil {
			return 0, err
		}
		stays, err := db.Select[models.Stay](ctx, `select * from stays where property_id = ? and stay_group_id = ? and id = any(?)
			order by id for update`, prop.ID, groupID, stayIDs)
		if err != nil {
			return 0, err
		}
		if len(stays) != len(stayIDs) {
			return 0, sql.ErrNoRows
		}
		if _, err := checkWaiverInput(&input); err != nil {
			return 0, err
		}
		taxes, err := db.Select[models.Tax](ctx, "select * from taxes where property_id = ? and id = any(?) and can_be_waived order by id", prop.ID, input.TaxIDs)
		if err != nil {
			return 0, err
		}
		if len(taxes) != len(input.TaxIDs) {
			return 0, ErrWaiverTaxes
		}
		return waiveEachStay(ctx, prop, actor, stays, taxes, input)
	})
}

func waiveEachStay(ctx context.Context, prop *models.Property, actor *models.User, stays []models.Stay, taxes []models.Tax, input TaxWaiverInput) (int, error) {
	reversed, waivedStays := 0, 0
	for _, stay := range stays {
		open, err := waivableGuestTaxes(ctx, prop, stay, slices.Clone(taxes))
		if err == nil {
			open, err = withoutWaivedTaxes(ctx, stay.ID, open)
		}
		if err != nil {
			return 0, err
		}
		if len(open) == 0 {
			continue
		}
		each := input
		each.TaxIDs = make([]int64, 0, len(open))
		for _, tax := range open {
			each.TaxIDs = append(each.TaxIDs, tax.ID)
		}
		n, err := waiveStayTaxTx(ctx, prop, actor, stay, each)
		if err != nil {
			return 0, err
		}
		reversed += n
		waivedStays++
	}
	if waivedStays == 0 {
		return 0, ErrTaxAlreadyWaived
	}
	return reversed, nil
}
