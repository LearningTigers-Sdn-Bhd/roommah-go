package ledger

import (
	"context"

	"go.laravel.com/db"

	"app/models"
)

func CancelCompanyPortalStays(ctx context.Context, prop *models.Property, actor *models.User, stayIDs []int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		cancelled := make([]models.Stay, 0, len(stayIDs))
		for _, id := range stayIDs {
			outcome, err := cancelStayTx(ctx, prop, actor, id, StaffCancelInput{
				DoNotCharge: true, Reason: "Free cancellation in the company portal", RemoveAddOns: true,
			})
			if err != nil {
				return err
			}
			cancelled = append(cancelled, outcome.result.Stay)
		}
		return db.AfterCommit(ctx, func(ctx context.Context) error {
			for _, stay := range cancelled {
				dispatchPostStayTransitionEffects(ctx, prop, actor, stay, models.StayCancelled)
			}
			return nil
		})
	})
}
