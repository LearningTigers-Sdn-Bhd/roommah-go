package commands

import (
	"context"
	"fmt"

	"go.laravel.com/console"

	"app/actions/channels"
)

type ChannelsFullSync struct{}

func (*ChannelsFullSync) Name() string { return "channels:full-sync" }

func (*ChannelsFullSync) Description() string {
	return "Queue nightly 500-day Channex ARI full sync for active channel properties"
}

func (*ChannelsFullSync) Run(ctx context.Context, c *console.Console) error {
	queued, err := channels.QueueNightlyChannelFullSync(ctx)
	if err != nil {
		return err
	}
	c.Line(fmt.Sprintf("Queued nightly channel full sync for %d property(s).", queued))
	return nil
}

type ChannelsPullRevisions struct{}

func (*ChannelsPullRevisions) Name() string { return "channels:pull-revisions" }

func (*ChannelsPullRevisions) Description() string {
	return "Pull unacknowledged Channex booking revisions as a webhook fallback"
}

func (*ChannelsPullRevisions) Run(ctx context.Context, c *console.Console) error {
	processed, err := channels.PullAllActiveChannelRevisions(ctx)
	if err != nil {
		return err
	}
	c.Line(fmt.Sprintf("Processed %d channel booking revision(s).", processed))
	return nil
}
