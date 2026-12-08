package operations

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/inventory"
	"app/actions/ledger"
	"app/models"
)

func buildPackageTimelineDiff(ctx context.Context, tp timelinePlan, nights []models.StayNight, input TimelineEditInput) (timelinePlan, error) {
	pkgPlan, err := ledger.PlanPackageStayDates(ctx, tp.stay, tp.plan, tp.targetType, nights, input.ArrivalDate, input.DepartureDate)
	if err != nil {
		return timelinePlan{}, err
	}
	keptByID := make(map[int64]bool, len(pkgPlan.Kept))
	for _, k := range pkgPlan.Kept {
		keptByID[k.ID] = true
	}
	tp.kept = pkgPlan.Kept
	for _, n := range nights {
		if !keptByID[n.ID] {
			tp.removed = append(tp.removed, n)
		}
	}
	tp.packageNights = pkgPlan.Nights
	tp.replaceAll = tp.stay.Status == models.StayConfirmed
	total := numeric.MustParse("0.00")
	for _, k := range tp.kept {
		total = total.Add(k.Amount).Round(2)
	}
	for _, pn := range tp.packageNights {
		total = total.Add(pn.Amount).Round(2)
	}
	tp.newTotal = total
	violations, err := inventory.CheckRestrictions(ctx, tp.plan.ID, tp.targetType.ID, input.ArrivalDate, input.DepartureDate)
	if err != nil {
		return timelinePlan{}, err
	}
	tp.restrictions = violations
	return tp, nil
}

func sumTimelineTotal(kept []models.StayNight, added []inventory.QuotedNight) numeric.Decimal {
	total := numeric.MustParse("0.00")
	for _, n := range kept {
		total = total.Add(n.Amount).Round(2)
	}
	for _, qn := range added {
		total = total.Add(qn.Amount).Round(2)
	}
	return total
}

func createTimelinePackageNights(ctx context.Context, tp timelinePlan) error {
	for _, pn := range tp.packageNights {
		night := models.StayNight{
			StayID: tp.stay.ID, Date: pn.Date, UnitID: new(tp.targetUnit.ID), RatePlanID: pn.RatePlanID,
			BaseAmount: pn.BaseAmount, ExtraAmount: pn.ExtraAmount,
			SupplementAmount: pn.SupplementAmount, DiscountAmount: pn.DiscountAmount,
			OverrideAmount: pn.OverrideAmount, OverrideReason: pn.OverrideReason, Amount: pn.Amount,
		}
		if err := model.Create(ctx, &night); err != nil {
			return err
		}
	}
	return nil
}
