package ledger

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

func SetStayMarketSegment(ctx context.Context, propertyID, stayID int64, actor *models.User, id *int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		stay, err := LockStay(ctx, propertyID, stayID)
		if err != nil || equalOptionalID(stay.MarketSegmentID, id) {
			return err
		}
		if err := validateMarketSegment(ctx, propertyID, id); err != nil {
			return err
		}
		before := stay.MarketSegmentID
		stay.MarketSegmentID = id
		if err := model.Save(ctx, &stay); err != nil {
			return err
		}
		return core.LogActivity(ctx, &propertyID, actor, "reservation.market_segment_updated", "stay", stayID,
			map[string]any{"old_market_segment_id": before, "market_segment_id": id})
	})
}

func equalOptionalID(a, b *int64) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
