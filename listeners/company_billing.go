package listeners

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/actions/accounting"
	"app/events"
	"app/jobs"
	"app/models"
)

func HandleCompanyBillingChanged(ctx context.Context, change events.CompanyBillingChanged) error {
	connection, err := accounting.Connection(ctx, change.PropertyID)
	if err != nil || !accounting.CompanyBillingEnabled(ctx, connection) {
		return err
	}
	p, err := model.Find[models.Property](ctx, change.PropertyID)
	if err != nil {
		return err
	}
	active, err := accounting.Active(ctx, &p)
	if err != nil || !active {
		return err
	}
	_, err = queue.Dispatch(ctx, jobs.ReconcileCompanyBilling{PropertyID: p.ID})
	return err
}
