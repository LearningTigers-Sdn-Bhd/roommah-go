package transport

import (
	"context"
	"slices"

	"go.laravel.com/db"
)

// checkCrew accepts available crew of the property, and anyone already on the row (current).
func checkCrew(ctx context.Context, propertyID int64, pick CrewPick, current []int64) error {
	if pick.InChargeID == nil && len(pick.AssistantIDs) > 0 {
		return refuse("in_charge_required", "in_charge_id", "Pick who is in charge first.")
	}
	ids := slices.Clone(pick.AssistantIDs)
	if pick.InChargeID != nil {
		ids = append(ids, *pick.InChargeID)
	}
	ids = slices.DeleteFunc(ids, func(id int64) bool { return slices.Contains(current, id) })
	if len(ids) == 0 {
		return nil
	}
	count, err := db.SelectOne[int](ctx, "select count(distinct id) from transport_crew where property_id = ? and active and id = any(?)", propertyID, ids)
	if err != nil {
		return err
	}
	if count != len(uniqueIDs(ids)) {
		return refuse("boat_unavailable", "in_charge_id", "Pick available crew members.")
	}
	return nil
}

func syncCrew(ctx context.Context, propertyID int64, table, column string, ownerID int64, pick CrewPick) error {
	if _, err := db.Exec(ctx, "delete from "+table+" where property_id = ? and "+column+" = ?", propertyID, ownerID); err != nil {
		return err
	}
	if pick.InChargeID != nil {
		if _, err := db.Exec(ctx, "insert into "+table+" (property_id, "+column+", crew_id, in_charge) values (?, ?, ?, true)", propertyID, ownerID, *pick.InChargeID); err != nil {
			return err
		}
	}
	for _, id := range uniqueIDs(pick.AssistantIDs) {
		if pick.InChargeID != nil && id == *pick.InChargeID {
			continue
		}
		if _, err := db.Exec(ctx, "insert into "+table+" (property_id, "+column+", crew_id, in_charge) values (?, ?, ?, false)", propertyID, ownerID, id); err != nil {
			return err
		}
	}
	return nil
}

func uniqueIDs(ids []int64) []int64 {
	out := slices.Clone(ids)
	slices.Sort(out)
	return slices.Compact(out)
}
