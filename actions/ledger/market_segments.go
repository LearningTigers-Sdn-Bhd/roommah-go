package ledger

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

var (
	ErrMarketSegmentName        = errors.New("a market segment already uses that name")
	ErrMarketSegmentUnavailable = errors.New("choose an available market segment for this property")
	ErrMarketSegmentInUse       = errors.New("this segment is used by a stay. Turn it off instead")
)

func AvailableMarketSegments(ctx context.Context, propertyID int64) ([]models.MarketSegment, error) {
	return model.Query[models.MarketSegment]().WhereEq("property_id", propertyID).WhereEq("active", true).
		WhereNull("archived_at").OrderBy("name").OrderBy("id").Get(ctx)
}

func SaveMarketSegment(ctx context.Context, propertyID, id int64, actor *models.User, name string, active bool) error {
	name = strings.TrimSpace(name)
	return db.Transaction(ctx, func(ctx context.Context) error {
		segment := models.MarketSegment{PropertyID: propertyID, Name: name, Active: active}
		event := "market_segment.created"
		var err error
		if id == 0 {
			err = model.Create(ctx, &segment)
		} else {
			segment, err = lockMarketSegment(ctx, propertyID, id)
			if err != nil || (segment.Name == name && segment.Active == active) {
				return err
			}
			segment.Name, segment.Active = name, active
			err = model.Save(ctx, &segment)
			event = "market_segment.updated"
		}
		if db.IsUniqueViolation(err) {
			return ErrMarketSegmentName
		}
		if err != nil {
			return err
		}
		return core.LogActivity(ctx, &propertyID, actor, event, "market_segment", segment.ID, map[string]any{"name": name, "active": active})
	})
}

func ArchiveMarketSegment(ctx context.Context, propertyID, id int64, actor *models.User) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		segment, err := lockMarketSegment(ctx, propertyID, id)
		if err != nil {
			return err
		}
		used, err := model.Query[models.Stay]().WhereEq("property_id", propertyID).WhereEq("market_segment_id", id).Exists(ctx)
		if err != nil {
			return err
		}
		if used {
			return ErrMarketSegmentInUse
		}
		segment.ArchivedAt = new(date.Now(ctx))
		segment.Active = false
		if err := model.Save(ctx, &segment); err != nil {
			return err
		}
		return core.LogActivity(ctx, &propertyID, actor, "market_segment.archived", "market_segment", id, nil)
	})
}

func lockMarketSegment(ctx context.Context, propertyID, id int64) (models.MarketSegment, error) {
	return model.Query[models.MarketSegment]().WhereEq("property_id", propertyID).WhereEq("id", id).
		WhereNull("archived_at").LockForUpdate().First(ctx)
}

func validateMarketSegment(ctx context.Context, propertyID int64, id *int64) error {
	if id == nil {
		return nil
	}
	segment, err := lockMarketSegment(ctx, propertyID, *id)
	if db.IsNotFound(err) || (err == nil && !segment.Active) {
		return ErrMarketSegmentUnavailable
	}
	return err
}
