package actions

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/feature"
	"go.laravel.com/model"

	"app/events"
	"app/features"
	"app/models"
)

const ChannelARIHorizonDays = 499

var ErrChannelFullSyncCooldown = errors.New("a full sync already ran within the last 24 hours")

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

func QueueChannelFullSync(ctx context.Context, prop *models.Property, actor *models.User, allowWithin24h bool) (int, error) {
	cp, err := model.Query[models.ChannelProperty]().WhereEq("property_id", prop.ID).First(ctx)
	if err != nil || cp.ExternalPropertyID == nil || *cp.ExternalPropertyID == "" {
		return 0, ErrChannelNotSynced
	}
	now := date.Now(ctx)
	if !allowWithin24h && cp.FullSyncedAt != nil && now.Sub(*cp.FullSyncedAt) < 24*time.Hour {
		return 0, ErrChannelFullSyncCooldown
	}

	today := propertyToday(ctx, prop.ID)
	horizon := today.AddDays(ChannelARIHorizonDays)

	utMappings, err := model.Query[models.ChannelUnitTypeMapping]().WhereEq("channel_property_id", cp.ID).Get(ctx)
	if err != nil {
		return 0, err
	}
	rpMappings, err := model.Query[models.ChannelRatePlanMapping]().WhereEq("channel_property_id", cp.ID).Get(ctx)
	if err != nil {
		return 0, err
	}

	// Clear stale errored outbox entries before queueing a full refresh.
	_, _ = db.Exec(ctx, "delete from channel_ari_changes where channel_property_id = ? and sent_at is null and last_error is not null", cp.ID)

	count := 0
	for _, utm := range utMappings {
		row := models.ChannelARIChange{
			PropertyID: prop.ID, ChannelPropertyID: cp.ID, UnitTypeID: utm.UnitTypeID,
			Kind: models.ARIKindAvailability, DateFrom: today, DateTo: horizon, CreatedAt: now,
		}
		if err := model.Create(ctx, &row); err != nil {
			return count, err
		}
		count++
	}
	for _, rpm := range rpMappings {
		row := models.ChannelARIChange{
			PropertyID: prop.ID, ChannelPropertyID: cp.ID, UnitTypeID: rpm.UnitTypeID,
			RatePlanID: new(rpm.RatePlanID), Kind: models.ARIKindRestrictions,
			DateFrom: today, DateTo: horizon, CreatedAt: now,
		}
		if err := model.Create(ctx, &row); err != nil {
			return count, err
		}
		count++
	}
	if count > 0 {
		_ = LogActivity(ctx, new(prop.ID), actor, "channel.full_sync_queued", "channel_property", cp.ID, map[string]any{
			"rows": count, "from": today.String(), "to": horizon.String(),
		})
		_ = event.Dispatch(ctx, events.ChannelARIFlushNeeded{ChannelPropertyID: cp.ID, DelaySeconds: 0})
	}
	return count, nil
}

func QueueNightlyChannelFullSync(ctx context.Context) (int, error) {
	cps, err := model.Query[models.ChannelProperty]().WhereEq("status", models.ChannelPropertySynced).Get(ctx)
	if err != nil {
		return 0, err
	}
	now := date.Now(ctx)
	queued := 0
	for _, cp := range cps {
		if cp.FullSyncedAt != nil && now.Sub(*cp.FullSyncedAt) < 12*time.Hour {
			continue
		}
		prop, err := model.Find[models.Property](ctx, cp.PropertyID)
		if err != nil || prop.Status != models.PropertyLive {
			continue
		}
		active, err := feature.For(&prop).Active(ctx, features.ChannelManager)
		if err != nil || !active {
			continue
		}
		if _, err := QueueChannelFullSync(ctx, &prop, nil, true); err == nil {
			queued++
		}
	}
	return queued, nil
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
	today := propertyToday(ctx, propertyID)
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

func propertyToday(ctx context.Context, propertyID int64) date.Date {
	if prop, err := model.Find[models.Property](ctx, propertyID); err == nil && !prop.BusinessDate.IsZero() {
		return prop.BusinessDate
	}
	now := date.Now(ctx)
	tz := "Asia/Kuala_Lumpur"
	if setting, err := model.Query[models.PropertySetting]().WhereEq("property_id", propertyID).First(ctx); err == nil && setting.TimeZone != "" {
		tz = setting.TimeZone
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		loc = time.UTC
	}
	local := now.In(loc)
	return date.Date{Year: local.Year(), Month: local.Month(), Day: local.Day()}
}
