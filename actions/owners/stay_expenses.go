package owners

import (
	"context"
	"errors"

	"go.laravel.com/db"

	"app/actions/ledger"
	"app/models"
)

var (
	ErrStayExpenseUnit = errors.New("Choose the unit assigned to this stay.")
	ErrStayExpenseKind = errors.New("Stay expenses must be one-off cleaning or supplies costs.")
)

func validateCostTarget(ctx context.Context, propertyID int64, cost models.PropertyCost, unitIDs []int64) error {
	if cost.StayID != nil {
		if cost.Scope != models.CostScopeChosenUnits || len(unitIDs) != 1 {
			return ErrStayExpenseUnit
		}
		if cost.Recurrence != models.CostOnce || (cost.Category != models.CostCatCleaning && cost.Category != models.CostCatSupplies) {
			return ErrStayExpenseKind
		}
		stay, err := ledger.LockStay(ctx, propertyID, *cost.StayID)
		if err != nil {
			return err
		}
		if stay.UnitID == nil || *stay.UnitID != unitIDs[0] {
			return ErrStayExpenseUnit
		}
	}
	if cost.Scope == models.CostScopeChosenUnits {
		return verifyUnitsActiveInProperty(ctx, propertyID, unitIDs)
	}
	return nil
}

type CostStayOption struct {
	ID        int64  `json:"id"`
	UnitID    int64  `json:"unitId"`
	Reference string `json:"reference"`
}

func CostStayOptions(ctx context.Context, propertyID int64) ([]CostStayOption, error) {
	return db.Select[CostStayOption](ctx, `select id,unit_id,reference from stays where property_id=? and unit_id is not null
		and status in ('confirmed','checked_in','checked_out') order by departure_date desc,id desc limit 250`, propertyID)
}
