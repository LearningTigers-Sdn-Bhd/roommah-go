package listeners

import (
	"context"

	"go.laravel.com/queue"

	"app/events"
	"app/jobs"
)

func HandleStayPasscodeSyncNeeded(ctx context.Context, e events.StayPasscodeSyncNeeded) error {
	_, err := queue.Dispatch(ctx, jobs.SyncStayPasscodes{
		PropertyID: e.PropertyID,
		StayID:     e.StayID,
		CheckedIn:  e.CheckedIn,
	})
	return err
}
