package ledger

import (
	"context"
	"errors"

	"go.laravel.com/db"
)

var ErrFolioHasEInvoice = errors.New("This folio is held by an active e-invoice. Cancel it in MyInvois or issue an adjustment note.")

func FolioHasEInvoice(ctx context.Context, propertyID, folioID int64) (bool, error) {
	return db.SelectOne[bool](ctx, `
        select exists (select 1 from e_invoice_submissions e
            where e.property_id = ? and e.status in ('preparing','submitted','valid') and (
                e.folio_id = ? or exists (
                    select 1 from e_invoice_submission_folios m where m.property_id = e.property_id
                    and m.submission_id = e.id and m.folio_id = ?
                )
            ))
    `, propertyID, folioID, folioID)
}
