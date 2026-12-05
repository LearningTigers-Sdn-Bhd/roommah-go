package jobs

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/actions/einvoice"
	"app/models"
)

type ProcessEInvoice struct {
	PropertyID int64
	ID         int64
	Refresh    bool
}

func (ProcessEInvoice) JobOptions() queue.Options {
	return queue.Options{Tries: 8, Backoff: []time.Duration{
		30 * time.Second, time.Minute, 2 * time.Minute, 3 * time.Minute, 5 * time.Minute, 5 * time.Minute, 10 * time.Minute,
	}}
}

func (j ProcessEInvoice) Handle(ctx context.Context) error {
	return einvoice.Process(ctx, j.PropertyID, j.ID, j.Refresh)
}

type CancelEInvoice struct {
	PropertyID int64
	ID         int64
}

func (CancelEInvoice) JobOptions() queue.Options {
	return queue.Options{Tries: 5, Backoff: []time.Duration{30 * time.Second, time.Minute, 5 * time.Minute}}
}

func (j CancelEInvoice) Handle(ctx context.Context) error {
	return einvoice.Cancel(ctx, j.PropertyID, j.ID)
}

type PrepareClosedFolioEInvoice struct {
	PropertyID int64
	StayID     int64
}

func (PrepareClosedFolioEInvoice) JobOptions() queue.Options {
	return queue.Options{Tries: 3, Backoff: []time.Duration{30 * time.Second, time.Minute}}
}

func (j PrepareClosedFolioEInvoice) Handle(ctx context.Context) error {
	p, err := model.Find[models.Property](ctx, j.PropertyID)
	if err != nil {
		return err
	}
	row, err := einvoice.PrepareAtClose(ctx, &p, j.StayID)
	if errors.Is(err, einvoice.ErrBuyer) || errors.Is(err, einvoice.ErrDocument) || errors.Is(err, einvoice.ErrUnavailable) || db.IsNotFound(err) {
		return nil
	}
	if err != nil || row.ID == 0 {
		return err
	}
	return QueueEInvoice(ctx, row)
}

type ConsolidateEInvoices struct {
	PropertyID int64
	Month      date.Date
}

func (ConsolidateEInvoices) JobOptions() queue.Options {
	return queue.Options{Tries: 3, Backoff: []time.Duration{time.Minute, 5 * time.Minute}}
}

func (j ConsolidateEInvoices) Handle(ctx context.Context) error {
	p, err := model.Find[models.Property](ctx, j.PropertyID)
	if err != nil {
		return err
	}
	result, err := einvoice.Monthly(ctx, &p, nil, j.Month)
	if errors.Is(err, einvoice.ErrUnavailable) {
		return nil
	}
	if err != nil {
		return err
	}
	var failed error
	for _, row := range result.Documents {
		failed = errors.Join(failed, QueueEInvoice(ctx, row))
	}
	return failed
}

func QueueEInvoice(ctx context.Context, row models.EInvoiceSubmission) error {
	if row.Status != models.EInvoicePreparing && row.Status != models.EInvoiceSubmitted {
		return nil
	}
	_, err := queue.Dispatch(ctx, ProcessEInvoice{PropertyID: row.PropertyID, ID: row.ID})
	return err
}
