package kiosk

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/actions/inventory"
	"app/actions/ledger"
	"app/models"
)

func ConciergeDayUseStart(ctx context.Context, propertyID int64) string {
	now := date.Now(ctx).In(core.PropertyLocation(ctx, propertyID))
	return fmt.Sprintf("%02d:%02d", now.Hour(), now.Minute()/30*30)
}

func ConciergeDayUseEnabled(ctx context.Context, propertyID int64) (bool, error) {
	return model.Query[models.RatePlan]().WhereEq("property_id", propertyID).WhereEq("pricing_basis", models.PricingDayUse).
		WhereEq("company_access", models.RatePlanEveryone).WhereEq("active", true).WhereNull("archived_at").Exists(ctx)
}

func conciergeDayUseOffers(ctx context.Context, p *models.Property, search ConciergeWalkInSearch) ([]ConciergeWalkInOffer, error) {
	start, end, err := ledger.DayUseSlot(search.Start, search.Hours)
	if err != nil || search.Hours > 12 || search.Start < ConciergeDayUseStart(ctx, p.ID) {
		return nil, ErrConciergeWalkInSearch
	}
	if p.BusinessDate != core.PropertyToday(ctx, p.ID) {
		return nil, ledger.ErrDayUseAuditPending
	}
	filter := model.Query[models.UnitType]().WhereEq("property_id", p.ID).WhereEq("sell_unit", models.SellUnitUnit).
		WhereNull("archived_at").Where("max_adults", ">=", search.Adults).OrderBy("position").OrderBy("id")
	if search.RoomTypeID != 0 {
		filter = filter.WhereEq("id", search.RoomTypeID)
	}
	kinds, err := filter.Get(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]ConciergeWalkInOffer, 0, len(kinds))
	for _, kind := range kinds {
		offer, err := cheapestConciergeDayUse(ctx, p, kind, search, start, end)
		if errors.Is(err, ErrConciergeWalkInGone) {
			continue
		}
		if err != nil {
			return nil, err
		}
		out = append(out, offer)
	}
	return out, nil
}

func cheapestConciergeDayUse(ctx context.Context, p *models.Property, kind models.UnitType, search ConciergeWalkInSearch, start, end int) (ConciergeWalkInOffer, error) {
	var best ConciergeWalkInOffer
	units, err := inventory.FreeDayUseUnits(ctx, p.ID, kind.ID, p.BusinessDate, start, end, 0)
	if err != nil {
		return best, err
	}
	clean := slices.DeleteFunc(units, func(unit models.Unit) bool { return unit.HousekeepingStatus == models.HousekeepingDirty })
	id, err := chooseConciergeWalkInUnit(ctx, p.ID, clean)
	if err != nil {
		return best, err
	}
	plans, err := db.Select[models.RatePlan](ctx, `
		select r.* from rate_plans r where r.property_id = ? and r.pricing_basis = 'day_use'
			and r.active and r.archived_at is null and r.company_access = 'everyone'
			and (r.unit_type_id = ? or exists (
				select 1 from rate_plan_unit_types m where m.rate_plan_id = r.id and m.unit_type_id = ?
			))
		order by r.id
	`, p.ID, kind.ID, kind.ID)
	if err != nil {
		return best, err
	}
	for _, plan := range plans {
		amount, err := inventory.QuoteDayUseWithParty(ctx, plan, kind.ID, p.BusinessDate, start, search.Hours,
			search.Adults, nil, nil, false, false)
		if err != nil {
			continue
		}
		if best.planID == 0 || amount.Cmp(best.Total) < 0 {
			best = ConciergeWalkInOffer{UnitTypeID: kind.ID, Name: kind.Name, Total: amount, planID: plan.ID, unitID: id}
		}
	}
	if best.planID == 0 {
		return best, ErrConciergeWalkInGone
	}
	best.Version = walkInFingerprint(p, search, best)
	return best, nil
}
