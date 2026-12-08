package inventory

import (
	"context"
	"slices"

	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

type rateQuoteParty struct {
	adults          int
	children        int
	beds            int
	pricedChildren  []models.RatePlanChildPrice
	sharesWithChild bool
}

func resolveRateQuoteParty(ctx context.Context, source models.RatePlan, adults, children int, ages []int) (rateQuoteParty, error) {
	if len(ages) == 0 {
		return rateQuoteParty{adults: adults, children: max(0, children), sharesWithChild: children > 0}, nil
	}
	if len(ages) != children {
		return rateQuoteParty{}, ErrChildAgesInvalid
	}
	groups, err := core.PropertyAgeGroups(ctx, source.PropertyID)
	if err != nil {
		return rateQuoteParty{}, err
	}
	groupIDs := make([]int64, 0, len(ages))
	party := rateQuoteParty{adults: adults}
	for _, age := range ages {
		if age < 0 || age > 17 {
			return party, ErrChildAgesInvalid
		}
		index := slices.IndexFunc(groups, func(g models.PropertyAgeGroup) bool { return g.MinAge <= age && age <= g.MaxAge })
		if index < 0 {
			party.adults++
			continue
		}
		groupIDs = append(groupIDs, groups[index].ID)
		party.sharesWithChild = party.sharesWithChild || index > 0 || len(groups) == 1
	}
	party.children = len(groupIDs)
	if party.children > 0 && source.PricingBasis == models.PricingPerGuest && !source.IsComplimentary {
		party.pricedChildren, err = pricesForChildGroups(ctx, source, groupIDs)
	}
	return party, err
}

func pricesForChildGroups(ctx context.Context, source models.RatePlan, groupIDs []int64) ([]models.RatePlanChildPrice, error) {
	configured, err := PlanChildPrices(ctx, source.PropertyID, source.ID)
	if err != nil {
		return nil, err
	}
	byGroup := make(map[int64]models.RatePlanChildPrice, len(configured))
	for _, p := range configured {
		byGroup[p.AgeGroupID] = p
	}
	prices := make([]models.RatePlanChildPrice, 0, len(groupIDs))
	for _, id := range groupIDs {
		price, ok := byGroup[id]
		if !ok || (price.Pricing != models.AgePriceFree && price.Value == nil) {
			return nil, ErrChildPriceMissing
		}
		prices = append(prices, price)
	}
	return prices, nil
}

func (p rateQuoteParty) childAmount(plan models.RatePlan, baseRate numeric.Decimal, occupancy map[int]numeric.Decimal) numeric.Decimal {
	if p.pricedChildren == nil {
		return plan.ExtraChildAmount.Mul(numeric.FromInt(int64(p.children))).Round(2)
	}
	oneAdult, ok := occupancy[1]
	if !ok {
		oneAdult = baseRate
	}
	var amount numeric.Decimal
	for _, price := range p.pricedChildren {
		switch price.Pricing {
		case models.AgePriceFixed:
			amount = amount.Add(*price.Value)
		case models.AgePricePercent:
			amount = amount.Add(oneAdult.Mul(*price.Value).Div(numeric.FromInt(100), 2))
		}
	}
	return amount.Round(2)
}
