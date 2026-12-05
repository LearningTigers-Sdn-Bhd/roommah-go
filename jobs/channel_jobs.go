package jobs

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/actions/channels"
	"app/models"
)

type SyncChannelStructure struct {
	PropertyID int64  `json:"property_id"`
	ActorID    *int64 `json:"actor_id"`
}

func (SyncChannelStructure) JobName() string { return "channex.sync_structure" }

func (SyncChannelStructure) JobOptions() queue.Options {
	return queue.Options{
		Tries:   3,
		Backoff: []time.Duration{30 * time.Second, 2 * time.Minute},
		Timeout: 5 * time.Minute,
	}
}

func (j SyncChannelStructure) Handle(ctx context.Context) error {
	prop, err := model.Find[models.Property](ctx, j.PropertyID)
	if err != nil {
		return err
	}
	var actor *models.User
	if j.ActorID != nil {
		if u, uErr := model.Find[models.User](ctx, *j.ActorID); uErr == nil {
			actor = &u
		}
	}
	_, err = channels.SyncChannelStructure(ctx, &prop, actor)
	return err
}

type FlushChannelARI struct {
	ChannelPropertyID int64 `json:"channel_property_id"`
}

func (FlushChannelARI) JobName() string { return "channex.flush_ari" }

func (j FlushChannelARI) DebounceID() string {
	return fmt.Sprintf("channex-ari-%d", j.ChannelPropertyID)
}

func (FlushChannelARI) JobOptions() queue.Options {
	return queue.Options{
		DebounceFor: 15 * time.Second,
		MaxWait:     time.Minute,
		Tries:       5,
		Backoff:     []time.Duration{60 * time.Second, 2 * time.Minute, 5 * time.Minute, 10 * time.Minute},
		Timeout:     2 * time.Minute,
	}
}

func (j FlushChannelARI) Handle(ctx context.Context) error {
	_, err := channels.FlushChannelARI(ctx, j.ChannelPropertyID)
	return err
}

type PullChannelRevisions struct {
	ChannelPropertyID int64 `json:"channel_property_id"`
}

func (PullChannelRevisions) JobName() string { return "channex.pull_revisions" }

func (PullChannelRevisions) JobOptions() queue.Options {
	return queue.Options{
		Tries:   3,
		Backoff: []time.Duration{30 * time.Second, 2 * time.Minute},
		Timeout: 2 * time.Minute,
	}
}

func (j PullChannelRevisions) Handle(ctx context.Context) error {
	_, err := channels.PullChannelRevisions(ctx, j.ChannelPropertyID)
	return err
}

type ProcessChannexBookingRevision struct {
	RevisionRowID int64 `json:"revision_row_id"`
}

func (ProcessChannexBookingRevision) JobName() string { return "channex.process_revision" }

func (ProcessChannexBookingRevision) JobOptions() queue.Options {
	return queue.Options{
		Tries:   3,
		Backoff: []time.Duration{30 * time.Second, 2 * time.Minute},
		Timeout: time.Minute,
	}
}

func (j ProcessChannexBookingRevision) Handle(ctx context.Context) error {
	return channels.ProcessChannexBookingRevision(ctx, j.RevisionRowID)
}
