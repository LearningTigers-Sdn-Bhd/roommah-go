package listeners

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/actions/einvoice"
	"app/events"
	"app/jobs"
	"app/models"
)

func HandleFolioClosed(ctx context.Context, e events.FolioClosed) error {
	p, err := model.Find[models.Property](ctx, e.PropertyID)
	if err != nil {
		return err
	}
	active, err := einvoice.Enabled(ctx, &p)
	if err != nil || !active {
		return err
	}
	settings, err := einvoice.Settings(ctx, p.ID)
	if err != nil || !settings.SendOnClose || !einvoice.Ready(ctx, &p, settings) {
		return err
	}
	_, err = queue.Dispatch(ctx, jobs.PrepareClosedFolioEInvoice{PropertyID: p.ID, StayID: e.StayID})
	return err
}
