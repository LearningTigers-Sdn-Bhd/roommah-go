package inventory

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/event"

	"app/actions/core"
	"app/events"
	"app/models"
)

func notifyRatePlanPrices(ctx context.Context, propertyID, planID int64) {
	today := core.PropertyToday(ctx, propertyID)
	notifyRateChange(ctx, propertyID, planID, 0, models.ARIKindRates, today, today.AddDays(ChannelARIHorizonDays))
}

func notifyRateChange(ctx context.Context, propertyID, planID, unitTypeID int64, kind models.ARIChangeKind, from, to date.Date) {
	_ = event.Dispatch(ctx, events.ChannelARIDirty{PropertyID: propertyID, UnitTypeID: unitTypeID, RatePlanID: &planID, Kind: kind, From: from, To: to})
	followers, err := activeRateFollowers(ctx, propertyID, planID)
	if err != nil {
		return
	}
	for _, plan := range followers {
		_ = event.Dispatch(ctx, events.ChannelARIDirty{PropertyID: propertyID, UnitTypeID: unitTypeID, RatePlanID: &plan.ID, Kind: models.ARIKindRates, From: from, To: to})
	}
}
