package ledger

import (
	"context"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

var (
	ErrFreeStayKind    = errors.New("Choose a valid stay type.")
	ErrOwnerUseOwner   = errors.New("Choose an active owner who owns the assigned unit for every night of the stay.")
	ErrFreeStayPrice   = errors.New("Room charges for a Free Stay must remain zero.")
	ErrStayExpenseUnit = errors.New("This stay has linked expenses. Reassign them before moving the stay to a different unit.")
)

func freeStayKind(input CreateStayInput, plan models.RatePlan) models.FreeStayKind {
	if input.FreeStayKind == models.StayOwnerUse {
		return models.StayOwnerUse
	}
	if plan.IsComplimentary || input.FreeStayKind == models.StayComplimentary {
		return models.StayComplimentary
	}
	return models.StayStandard
}

func validateFreeStay(ctx context.Context, propertyID int64, unitID *int64, input CreateStayInput) error {
	switch input.FreeStayKind {
	case "", models.StayStandard, models.StayComplimentary:
		if input.OwnerUseOwnerID != nil {
			return ErrFreeStayKind
		}
		return nil
	case models.StayOwnerUse:
		if input.UnitID == nil {
			return ErrOwnerUseOwner
		}
		return ValidateStayOwner(ctx, propertyID, unitID, input.OwnerUseOwnerID, input.ArrivalDate, input.DepartureDate)
	default:
		return ErrFreeStayKind
	}
}

func ValidateStayOwner(ctx context.Context, propertyID int64, unitID, ownerID *int64, from, to date.Date) error {
	if unitID == nil || ownerID == nil {
		return ErrOwnerUseOwner
	}
	ok, err := db.SelectOne[bool](ctx, `
		select exists(select 1 from unit_owners o where o.property_id=scope.property_id and o.id=scope.owner_id and o.archived_at is null)
			and not exists(
				select 1 from generate_series(0,scope.last_day-scope.first_day-1) d(day_offset)
				where not exists(select 1 from unit_ownership_periods p
					join unit_ownership_shares sh on sh.period_id=p.id and sh.property_id=p.property_id
					where p.property_id=scope.property_id and p.unit_id=scope.unit_id and sh.unit_owner_id=scope.owner_id
						and p.starts_on<=scope.first_day+d.day_offset and (p.ends_on is null or p.ends_on>=scope.first_day+d.day_offset))
			)
		from (select ?::bigint property_id,?::bigint unit_id,?::bigint owner_id,?::date first_day,?::date last_day) scope
	`, propertyID, *unitID, *ownerID, from, to)
	if err != nil {
		return err
	}
	if !ok {
		return ErrOwnerUseOwner
	}
	return nil
}

func EnsureNoLinkedStayExpenses(ctx context.Context, propertyID, stayID int64) error {
	linked, err := db.SelectOne[bool](ctx, "select exists(select 1 from property_costs where property_id=? and stay_id=? and archived_at is null)", propertyID, stayID)
	if err != nil {
		return err
	}
	if linked {
		return ErrStayExpenseUnit
	}
	return nil
}
