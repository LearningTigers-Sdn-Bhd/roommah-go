package jobs

import (
	"context"

	"app/actions"
)

type ProcessCurlecEvent struct {
	EventRowID int64 `json:"event_row_id"`
}

func (ProcessCurlecEvent) JobName() string { return "curlec.process_event" }

func (j ProcessCurlecEvent) Handle(ctx context.Context) error {
	return actions.ProcessCurlecEvent(ctx, j.EventRowID)
}
