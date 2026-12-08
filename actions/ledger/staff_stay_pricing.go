package ledger

import (
	"context"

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
	quote, err := inventory.QuoteStay(ctx, pricingPlan, unitType, input.ArrivalDate, input.DepartureDate, input.Adults, input.Children, input.ChildAges...)
	if err != nil {
		return inventory.StayQuote{}, nil, err
	}
	unitID, err := pickUnitForStay(ctx, prop.ID, unitType.ID, input.UnitID, input.ArrivalDate, input.DepartureDate)
	return quote, unitID, err
}
