package actions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services"
)

type FlushARIResult struct {
	AvailabilitySpans int
	RestrictionSpans  int
	AvailabilityTask  string
	RestrictionsTask  string
	PausedUntil       *time.Time
}

func FlushChannelARI(ctx context.Context, channelPropertyID int64) (FlushARIResult, error) {
	svc := services.From(ctx)
	if !svc.ChannexConfigured() {
		return FlushARIResult{}, services.ErrChannexNotConfigured
	}
	cp, err := model.Find[models.ChannelProperty](ctx, channelPropertyID)
	if err != nil || cp.ExternalPropertyID == nil || *cp.ExternalPropertyID == "" {
		return FlushARIResult{}, err
	}
	prop, err := model.Find[models.Property](ctx, cp.PropertyID)
	if err != nil || prop.Status != models.PropertyLive {
		return FlushARIResult{}, err
	}
	now := date.Now(ctx)
	if cp.PausedUntil != nil && cp.PausedUntil.After(now) {
		return FlushARIResult{PausedUntil: cp.PausedUntil}, nil
	}

	pending, err := db.Select[models.ChannelARIChange](ctx, `
		select * from channel_ari_changes
		where channel_property_id = ? and sent_at is null and (last_error is null or last_error = '')
		order by id asc
	`, cp.ID)
	if err != nil || len(pending) == 0 {
		return FlushARIResult{}, err
	}

	var availRows, restRows []models.ChannelARIChange
	for _, r := range pending {
		if r.Kind == models.ARIKindAvailability {
			availRows = append(availRows, r)
		} else {
			restRows = append(restRows, r)
		}
	}

	var res FlushARIResult
	if len(availRows) > 0 {
		spans, taskID, err := flushAvailabilityBatch(ctx, &cp, availRows, svc.Channex)
		if err != nil {
			return res, handleARIPushFailure(ctx, &cp, availRows, err)
		}
		res.AvailabilitySpans, res.AvailabilityTask = spans, taskID
	}
	if len(restRows) > 0 {
		spans, taskID, err := flushRestrictionsBatch(ctx, &cp, restRows, svc.Channex)
		if err != nil {
			return res, handleARIPushFailure(ctx, &cp, restRows, err)
		}
		res.RestrictionSpans, res.RestrictionsTask = spans, taskID
	}

	return res, finalizeChannelPropertyFlush(ctx, &cp, pending)
}

func flushAvailabilityBatch(ctx context.Context, cp *models.ChannelProperty, rows []models.ChannelARIChange, gw services.ChannexGateway) (int, string, error) {
	utMap, err := loadUnitTypeExtMap(ctx, cp.ID)
	if err != nil {
		return 0, "", err
	}
	byType := mergeRangesByUnitType(rows)
	var values []services.ChannexAvailabilityValue

	for utID, ranges := range byType {
		extRT, ok := utMap[utID]
		if !ok {
			continue
		}
		for _, rg := range ranges {
			availMap, err := UnitTypeAvailability(ctx, cp.PropertyID, []int64{utID}, rg.from, rg.to.AddDays(1))
			if err != nil {
				return 0, "", err
			}
			values = append(values, compressAvailabilitySpans(*cp.ExternalPropertyID, extRT, availMap[utID])...)
		}
	}
	if len(values) == 0 {
		return 0, "", markARIRowsSent(ctx, rows, "")
	}
	pushRes, err := gw.PushAvailability(ctx, values)
	if err != nil {
		return 0, "", err
	}
	if len(pushRes.Warnings) > 0 {
		return 0, "", &services.ChannexHTTPError{StatusCode: 422, Message: strings.Join(pushRes.Warnings, "; ")}
	}
	return len(values), pushRes.TaskID, markARIRowsSent(ctx, rows, pushRes.TaskID)
}

func flushRestrictionsBatch(ctx context.Context, cp *models.ChannelProperty, rows []models.ChannelARIChange, gw services.ChannexGateway) (int, string, error) {
	rpMap, err := loadRatePlanExtMap(ctx, cp.ID)
	if err != nil {
		return 0, "", err
	}
	byPair := mergeRangesByPair(rows)
	var values []services.ChannexRestrictionValue

	for pair, ranges := range byPair {
		rpm, ok := rpMap[pair]
		if !ok {
			continue
		}
		plan, err := model.Find[models.RatePlan](ctx, pair.ratePlanID)
		if err != nil {
			continue
		}
		ut, err := model.Find[models.UnitType](ctx, pair.unitTypeID)
		if err != nil {
			continue
		}
		for _, rg := range ranges {
			dayVals, err := buildRestrictionDays(ctx, cp.PropertyID, *cp.ExternalPropertyID, rpm, plan, ut, rg.from, rg.to)
			if err != nil {
				return 0, "", err
			}
			values = append(values, compressRestrictionSpans(dayVals)...)
		}
	}
	if len(values) == 0 {
		return 0, "", markARIRowsSent(ctx, rows, "")
	}
	pushRes, err := gw.PushRestrictions(ctx, values)
	if err != nil {
		return 0, "", err
	}
	if len(pushRes.Warnings) > 0 {
		return 0, "", &services.ChannexHTTPError{StatusCode: 422, Message: strings.Join(pushRes.Warnings, "; ")}
	}
	return len(values), pushRes.TaskID, markARIRowsSent(ctx, rows, pushRes.TaskID)
}

func markARIRowsSent(ctx context.Context, rows []models.ChannelARIChange, taskID string) error {
	now := date.Now(ctx)
	var tid *string
	if strings.TrimSpace(taskID) != "" {
		tid = &taskID
	}
	for _, r := range rows {
		if _, err := db.Exec(ctx, "update channel_ari_changes set sent_at = ?, task_id = ?, last_error = null where id = ?", now, tid, r.ID); err != nil {
			return err
		}
	}
	return nil
}

func handleARIPushFailure(ctx context.Context, cp *models.ChannelProperty, rows []models.ChannelARIChange, pushErr error) error {
	now := date.Now(ctx)
	var httpErr *services.ChannexHTTPError
	if errors.As(pushErr, &httpErr) && httpErr.IsRetryable() {
		maxAttempts := 0
		for _, r := range rows {
			next := r.Attempts + 1
			if next > maxAttempts {
				maxAttempts = next
			}
			_, _ = db.Exec(ctx, "update channel_ari_changes set attempts = ? where id = ?", next, r.ID)
		}
		backoff := time.Duration(60*math.Pow(2, float64(max(0, maxAttempts-1)))) * time.Second
		if backoff > 15*time.Minute {
			backoff = 15 * time.Minute
		}
		if httpErr.RetryAfter > backoff {
			backoff = httpErr.RetryAfter
		}
		until := now.Add(backoff)
		msg := fmt.Sprintf("Paused after rate limit or server error (%d): %s", httpErr.StatusCode, httpErr.Message)
		cp.PausedUntil = &until
		cp.Status = models.ChannelPropertyPaused
		cp.LastError = &msg
		_ = model.Save(ctx, cp)
		return pushErr
	}

	msg := pushErr.Error()
	for _, r := range rows {
		_, _ = db.Exec(ctx, "update channel_ari_changes set last_error = ?, attempts = attempts + 1 where id = ?", msg, r.ID)
	}
	payload, _ := json.Marshal(map[string]any{"error": msg, "rows": len(rows)})
	_ = RecordChannelAlert(ctx, cp.PropertyID, cp.ID, models.AlertRateError, nil, nil, string(payload))
	return pushErr
}

func finalizeChannelPropertyFlush(ctx context.Context, cp *models.ChannelProperty, rows []models.ChannelARIChange) error {
	now := date.Now(ctx)
	cp.ChangesSentAt = &now
	cp.PausedUntil = nil
	cp.Status = models.ChannelPropertySynced
	cp.LastError = nil
	for _, r := range rows {
		if r.DateFrom.DaysUntil(r.DateTo) >= 400 {
			cp.FullSyncedAt = &now
			break
		}
	}
	return model.Save(ctx, cp)
}

func loadUnitTypeExtMap(ctx context.Context, cpID int64) (map[int64]string, error) {
	rows, err := model.Query[models.ChannelUnitTypeMapping]().WhereEq("channel_property_id", cpID).Get(ctx)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]string, len(rows))
	for _, r := range rows {
		out[r.UnitTypeID] = r.ExternalRoomTypeID
	}
	return out, nil
}

func loadRatePlanExtMap(ctx context.Context, cpID int64) (map[pairKey]models.ChannelRatePlanMapping, error) {
	rows, err := model.Query[models.ChannelRatePlanMapping]().WhereEq("channel_property_id", cpID).Get(ctx)
	if err != nil {
		return nil, err
	}
	out := make(map[pairKey]models.ChannelRatePlanMapping, len(rows))
	for _, r := range rows {
		out[pairKey{unitTypeID: r.UnitTypeID, ratePlanID: r.RatePlanID}] = r
	}
	return out, nil
}
