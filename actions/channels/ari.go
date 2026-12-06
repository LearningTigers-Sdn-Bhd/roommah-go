package channels

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/feature"
	"go.laravel.com/model"

	"app/actions/core"
	"app/actions/inventory"
	"app/events"
	"app/features"
	"app/models"
)

var ErrChannelFullSyncCooldown = errors.New("a full sync already ran within the last 24 hours")

func QueueChannelFullSync(ctx context.Context, prop *models.Property, actor *models.User, allowWithin24h bool) (int, error) {
	if err := requireChannelPush(ctx, prop.ID); err != nil {
		return 0, err
	}
	cp, err := model.Query[models.ChannelProperty]().WhereEq("property_id", prop.ID).First(ctx)
	if err != nil || cp.ExternalPropertyID == nil || *cp.ExternalPropertyID == "" {
		return 0, ErrChannelNotSynced
	}
	now := date.Now(ctx)
	if !allowWithin24h && cp.FullSyncedAt != nil && now.Sub(*cp.FullSyncedAt) < 24*time.Hour {
		return 0, ErrChannelFullSyncCooldown
	}

	today := core.PropertyToday(ctx, prop.ID)
	horizon := today.AddDays(inventory.ChannelARIHorizonDays)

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
		_ = core.LogActivity(ctx, new(prop.ID), actor, "channel.full_sync_queued", "channel_property", cp.ID, map[string]any{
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
