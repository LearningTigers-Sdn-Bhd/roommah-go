package einvoice

import (
	"context"

	"go.laravel.com/db"

	"app/models"
)

func PrepareAtClose(ctx context.Context, p *models.Property, stayID int64) (models.EInvoiceSubmission, error) {
	setting, err := Settings(ctx, p.ID)
	if err != nil || !setting.SendOnClose || !Ready(ctx, p, setting) {
		return models.EInvoiceSubmission{}, err
	}
	individual, err := db.SelectOne[bool](ctx, `
        select exists (select 1 from stays s join guests g on g.id = s.guest_id and g.property_id = s.property_id
            where s.property_id = ? and s.id = ? and not s.test_booking and g.tax_number_encrypted is not null)
    `, p.ID, stayID)
	if err != nil || !individual {
		return models.EInvoiceSubmission{}, err
	}
	return PrepareFolio(ctx, p, nil, stayID, "on-close")
}
