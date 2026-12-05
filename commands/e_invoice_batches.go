package commands

import (
	"context"
	"errors"

	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/queue"

	"app/actions/einvoice"
	"app/jobs"
	"app/models"
)

type MonthlyEInvoices struct{}

func (*MonthlyEInvoices) Name() string { return "einvoices:consolidate" }

func (*MonthlyEInvoices) Description() string {
	return "Queue last month's eligible folios for consolidation"
}

func (*MonthlyEInvoices) Run(ctx context.Context, _ *console.Console) error {
	properties, err := db.Select[models.Property](ctx, `
        select p.* from properties p join e_invoice_settings e on e.property_id = p.id
        where e.enabled and e.consolidate order by p.id
    `)
	if err != nil {
		return err
	}
	var failed error
	for _, p := range properties {
		active, err := einvoice.Enabled(ctx, &p)
		failed = errors.Join(failed, err)
		if active && err == nil {
			_, err = queue.Dispatch(ctx, jobs.ConsolidateEInvoices{PropertyID: p.ID, Month: einvoice.PreviousMonth(ctx, p.ID)})
			failed = errors.Join(failed, err)
		}
	}
	return failed
}

type RecoverEInvoices struct{}

func (*RecoverEInvoices) Name() string { return "einvoices:recover" }

func (*RecoverEInvoices) Description() string {
	return "Recover e-invoices prepared before a queue dispatch failed"
}

func (*RecoverEInvoices) Run(ctx context.Context, _ *console.Console) error {
	rows, err := db.Select[models.EInvoiceSubmission](ctx, `
        select e.* from e_invoice_submissions e join e_invoice_settings s on s.property_id = e.property_id
        where s.enabled and e.status = 'preparing' and e.sent_at is null and e.status_message is null
        and e.created_at < ? - interval '2 minutes'
        order by e.id limit 500
    `, date.Now(ctx))
	if err != nil {
		return err
	}
	var failed error
	for _, row := range rows {
		failed = errors.Join(failed, jobs.QueueEInvoice(ctx, row))
	}
	return failed
}
