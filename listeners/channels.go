package listeners

import (
	"context"
	"time"

	"go.laravel.com/queue"

	"app/actions/inventory"
	"app/events"
	"app/jobs"
)

func HandleChannelARIDirty(ctx context.Context, e events.ChannelARIDirty) error {
	return inventory.RecordChannelARIChange(ctx, e.PropertyID, e.UnitTypeID, e.RatePlanID, e.Kind, e.From, e.To)
}

func HandleChannelARIFlushNeeded(ctx context.Context, e events.ChannelARIFlushNeeded) error {
	if e.DelaySeconds > 0 {
		_, err := queue.Delay(time.Duration(e.DelaySeconds)*time.Second).
			Dispatch(ctx, jobs.FlushChannelARI{ChannelPropertyID: e.ChannelPropertyID})
		return err
	}
	_, err := queue.Dispatch(ctx, jobs.FlushChannelARI{ChannelPropertyID: e.ChannelPropertyID})
	return err
}

func HandleChannelRevisionsPullNeeded(ctx context.Context, e events.ChannelRevisionsPullNeeded) error {
	_, err := queue.Dispatch(ctx, jobs.PullChannelRevisions{ChannelPropertyID: e.ChannelPropertyID})
	return err
}

func HandleChannelRevisionIngestNeeded(ctx context.Context, e events.ChannelRevisionIngestNeeded) error {
	_, err := queue.Dispatch(ctx, jobs.ProcessChannexBookingRevision{RevisionRowID: e.RevisionRowID})
	return err
}
