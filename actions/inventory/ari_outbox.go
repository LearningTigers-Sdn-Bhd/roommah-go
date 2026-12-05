package inventory

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/event"
	"go.laravel.com/feature"
	"go.laravel.com/model"

	"app/actions/core"
	"app/events"
	"app/features"
	"app/models"
)

const ChannelARIHorizonDays = 499

func RecordChannelARIChange(
	ctx context.Context,
	propertyID int64,
	unitTypeID int64,
	ratePlanID *int64,
	kind models.ARIChangeKind,
	from, to date.Date,
) error {
	prop, err := model.Find[models.Property](ctx, propertyID)
	if err != nil || prop.Status != models.PropertyLive {
		return nil
	}
	active, err := feature.For(&prop).Active(ctx, features.ChannelManager)
	if err != nil || !active {
		return nil
	}
	cp, err := model.Query[models.ChannelProperty]().WhereEq("property_id", prop.ID).First(ctx)
	if err != nil || cp.ExternalPropertyID == nil || *cp.ExternalPropertyID == "" {
		return nil
	}

	winFrom, winTo, ok := clipToARIWindow(ctx, prop.ID, from, to)
	if !ok {
		return nil
	}

	inserted, err := insertARIOutboxRows(ctx, prop.ID, cp.ID, unitTypeID, ratePlanID, kind, winFrom, winTo)
	if err != nil || !inserted {
		return err
	}
	return event.Dispatch(ctx, events.ChannelARIFlushNeeded{ChannelPropertyID: cp.ID, DelaySeconds: 15})
}

func insertARIOutboxRows(
	ctx context.Context,
	propID, cpID, unitTypeID int64,
	ratePlanID *int64,
	kind models.ARIChangeKind,
	from, to date.Date,
) (bool, error) {
	now := date.Now(ctx)
	inserted := false
	if kind == models.ARIKindAvailability {
		utIDs, err := mappedUnitTypeIDsForARI(ctx, cpID, unitTypeID)
		if err != nil {
			return false, err
		}
		for _, utID := range utIDs {
			row := models.ChannelARIChange{
				PropertyID: propID, ChannelPropertyID: cpID, UnitTypeID: utID,
				Kind: models.ARIKindAvailability, DateFrom: from, DateTo: to, CreatedAt: now,
			}
			if err := model.Create(ctx, &row); err != nil {
				return inserted, err
			}
			inserted = true
		}
		return inserted, nil
	}

	q := model.Query[models.ChannelRatePlanMapping]().WhereEq("channel_property_id", cpID)
	if unitTypeID > 0 {
		q = q.WhereEq("unit_type_id", unitTypeID)
	}
	if ratePlanID != nil && *ratePlanID > 0 {
		q = q.WhereEq("rate_plan_id", *ratePlanID)
	}
	rpMappings, err := q.Get(ctx)
	if err != nil {
		return false, err
	}
	for _, rpm := range rpMappings {
		row := models.ChannelARIChange{
			PropertyID: propID, ChannelPropertyID: cpID, UnitTypeID: rpm.UnitTypeID,
			RatePlanID: new(rpm.RatePlanID), Kind: kind, DateFrom: from, DateTo: to, CreatedAt: now,
		}
		if err := model.Create(ctx, &row); err != nil {
			return inserted, err
		}
		inserted = true
	}
	return inserted, nil
}

func mappedUnitTypeIDsForARI(ctx context.Context, cpID, unitTypeID int64) ([]int64, error) {
	q := model.Query[models.ChannelUnitTypeMapping]().WhereEq("channel_property_id", cpID)
	if unitTypeID > 0 {
		q = q.WhereEq("unit_type_id", unitTypeID)
	}
	rows, err := q.Get(ctx)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, len(rows))
	for i, r := range rows {
		ids[i] = r.UnitTypeID
	}
	return ids, nil
}

func clipToARIWindow(ctx context.Context, propertyID int64, from, to date.Date) (date.Date, date.Date, bool) {
	today := core.PropertyToday(ctx, propertyID)
	horizon := today.AddDays(ChannelARIHorizonDays)
	if to.Before(today) || from.After(horizon) {
		return date.Date{}, date.Date{}, false
	}
	if from.Before(today) {
		from = today
	}
	if to.After(horizon) {
		to = horizon
	}
	if to.Before(from) {
		return date.Date{}, date.Date{}, false
	}
	return from, to, true
}
