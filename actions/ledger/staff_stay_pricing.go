package ledger

import (
	"context"
	"fmt"

	"go.laravel.com/numeric"

	"app/actions/core"
	"app/actions/inventory"
	"app/models"
)

func prepareStaffStay(ctx context.Context, prop *models.Property, plan models.RatePlan, unitType models.UnitType, input *CreateStayInput) (inventory.StayQuote, *int64, error) {
	if input.StayType == models.StayDayUse {
		block, err := prepareStaffDayUse(ctx, prop, plan, *input)
		if err != nil {
			return inventory.StayQuote{}, nil, err
		}
		input.dayUse = &block
		return inventory.StayQuote{Total: block.amount}, input.UnitID, nil
	}
	if err := CheckStayRestrictions(ctx, plan.ID, unitType.ID, *input); err != nil {
		return inventory.StayQuote{}, nil, err
	}
	pricingPlan := plan
	pricingPlan.IsComplimentary = freeStayKind(*input, plan) != models.StayStandard
	var quote inventory.StayQuote
	var err error
	if input.packageLeg {
		quote, err = preparePackageLegQuote(ctx, pricingPlan, *input)
	} else {
		quote, err = inventory.QuoteStay(ctx, pricingPlan, unitType, input.ArrivalDate, input.DepartureDate, input.Adults, input.Children, input.ChildAges...)
		if err == nil && input.OverrideTotal != nil && plan.IsPackage() && !pricingPlan.IsComplimentary {
			if core.TrimOptional(input.OverrideReason) == nil {
				return inventory.StayQuote{}, nil, ErrReasonRequired
			}
			if !inventory.ValidDayUseAmount(*input.OverrideTotal) {
				return inventory.StayQuote{}, nil, inventory.ErrDayUseAmount
			}
			quote, err = spreadPackageOverrideQuote(ctx, plan, quote, *input.OverrideTotal, input.Adults+max(0, input.Children))
		}
	}
	if err != nil {
		return inventory.StayQuote{}, nil, err
	}
	unitID, err := pickStayAssignmentTx(ctx, prop.ID, unitType, input)
	return quote, unitID, err
}

func preparePackageLegQuote(ctx context.Context, plan models.RatePlan, input CreateStayInput) (inventory.StayQuote, error) {
	nightsCount := input.ArrivalDate.DaysUntil(input.DepartureDate)
	zero := numeric.MustParse("0.00")
	nights := make([]inventory.QuotedNight, nightsCount)
	for i := range nightsCount {
		nights[i] = inventory.QuotedNight{
			Date: input.ArrivalDate.AddDays(i), BaseAmount: zero, ExtraAmount: zero,
			SupplementAmount: zero, DiscountAmount: zero, Amount: zero,
		}
	}
	q := inventory.StayQuote{Nights: nights, DiscountAmount: zero, Total: zero}
	if plan.IsComplimentary || input.OverrideTotal == nil {
		return q, nil
	}
	return spreadPackageOverrideQuote(ctx, plan, q, *input.OverrideTotal, input.Adults+max(0, input.Children))
}

func spreadPackageOverrideQuote(ctx context.Context, plan models.RatePlan, quote inventory.StayQuote, total numeric.Decimal, guests int) (inventory.StayQuote, error) {
	inclusions, err := inventory.RatePlanInclusions(ctx, plan.PropertyID, plan.ID)
	if err != nil {
		return inventory.StayQuote{}, err
	}
	flags := make([]bool, len(quote.Nights))
	if len(flags) > 0 {
		flags[0] = true
	}
	amounts, err := inventory.SpreadByInclusions(total.Round(2), flags, inclusions, max(1, guests))
	if err != nil {
		return inventory.StayQuote{}, err
	}
	zero := numeric.MustParse("0.00")
	for i := range quote.Nights {
		quote.Nights[i].BaseAmount = amounts[i]
		quote.Nights[i].ExtraAmount = zero
		quote.Nights[i].SupplementAmount = zero
		quote.Nights[i].DiscountAmount = zero
		quote.Nights[i].Amount = amounts[i]
	}
	quote.Total = total.Round(2)
	return quote, nil
}

func NextStayReference(ctx context.Context, propertyID int64, code string) (string, error) {
	next, err := core.NextPropertySequence(ctx, "stays", propertyID)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s-%05d", code, next), nil
}
