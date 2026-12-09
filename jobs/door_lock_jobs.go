package jobs

import (
	"context"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/actions/doorlocks"
	"app/models"
)

type SyncStayPasscodes struct {
	PropertyID int64 `json:"property_id"`
	StayID     int64 `json:"stay_id"`
	CheckedIn  bool  `json:"checked_in,omitempty"`
}

func (SyncStayPasscodes) JobName() string { return "ttlock.sync_stay_passcodes" }

func (SyncStayPasscodes) JobOptions() queue.Options {
	return queue.Options{
		Tries:   4,
		Backoff: []time.Duration{30 * time.Second, 2 * time.Minute, 5 * time.Minute, 10 * time.Minute},
		Timeout: 2 * time.Minute,
	}
}

func (j SyncStayPasscodes) Handle(ctx context.Context) error {
	if j.CheckedIn {
		if err := doorlocks.QueueStayKeyCards(ctx, j.PropertyID, j.StayID); err != nil {
			return err
		}
	}
	return doorlocks.SyncStayPasscodes(ctx, j.PropertyID, j.StayID)
}

type SyncDoorLocks struct {
	PropertyID int64  `json:"property_id"`
	ActorID    *int64 `json:"actor_id"`
}

func (SyncDoorLocks) JobName() string { return "ttlock.sync_locks" }

func (SyncDoorLocks) JobOptions() queue.Options {
	return queue.Options{
		Tries:   3,
		Backoff: []time.Duration{30 * time.Second, 2 * time.Minute},
		Timeout: 2 * time.Minute,
	}
}

func (j SyncDoorLocks) Handle(ctx context.Context) error {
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
	_, err = doorlocks.SyncDoorLocks(ctx, &prop, actor)
	return err
}
