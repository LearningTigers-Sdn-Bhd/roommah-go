package ledger

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/event"

	"app/events"
)

func queueCompanyBillingAfterCommit(ctx context.Context, propertyID int64) error {
	return db.AfterCommit(ctx, func(ctx context.Context) error {
		return event.Dispatch(ctx, events.CompanyBillingChanged{PropertyID: propertyID})
	})
}
