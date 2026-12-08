package ledger

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/numeric"
)

func OldSystemInvoiceCreditHeadroom(ctx context.Context, propertyID, companyID int64, limit numeric.Decimal) (numeric.Decimal, error) {
	return db.SelectOne[numeric.Decimal](ctx, `
		select ? - ar.balance - coalesce((
			select sum(greatest(open_folio.balance, 0)) from (
				select sum(l.amount) as balance
				from folios f join folio_lines l on l.folio_id = f.id
				where f.property_id = c.property_id and f.payer_company_id = c.id and f.status = 'open'
				group by f.id
			) open_folio
		), 0)
		from companies c `+companyArBalanceJoin+`
		where c.property_id = ? and c.id = ?`, limit, propertyID, companyID)
}
