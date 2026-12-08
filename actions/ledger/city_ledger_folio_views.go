package ledger

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/models"
)

type CityLedgerFolioView struct {
	FolioID        int64           `json:"-"`
	InvoiceID      *int64          `json:"invoice_id"`
	InvoiceNumber  *string         `json:"invoice_number"`
	CanSettle      bool            `json:"can_settle"`
	EInvoiceLocked bool            `json:"einvoice_locked"`
	CreditNotes    []string        `json:"credit_notes"`
	Warning        string          `json:"warning"`
	Payer          string          `json:"-"`
	OverBy         numeric.Decimal `json:"-"`
}

func CityLedgerFolioViews(ctx context.Context, prop *models.Property, folios []GroupFolioView) (map[int64]CityLedgerFolioView, error) {
	byID := make(map[int64]CityLedgerFolioView)
	ids := make([]int64, 0, len(folios))
	for _, f := range folios {
		if f.MasterStayGroupID != nil || f.ThirdPartyStayGroupID != nil {
			ids = append(ids, f.ID)
		}
	}
	if len(ids) == 0 {
		return byID, nil
	}
	rows, err := cityLedgerFolioRows(ctx, prop.ID, ids)
	for _, row := range rows {
		if row.CanSettle && row.OverBy.Sign() > 0 {
			row.Warning = fmt.Sprintf("%s is over its credit limit by %s %s. The invoice is still issued.", row.Payer, prop.Currency, row.OverBy.Round(2))
		}
		byID[row.FolioID] = row
	}
	return byID, err
}

func cityLedgerFolioRows(ctx context.Context, propertyID int64, ids []int64) ([]CityLedgerFolioView, error) {
	return db.Select[CityLedgerFolioView](ctx, `with targets as (
		select * from folios where property_id = ? and id = any(?)
	), open_balances as (
		select f.id, f.payer_company_id, sum(l.amount) as balance
		from folios f join folio_lines l on l.folio_id = f.id
		where f.property_id = ? and f.status = 'open' and f.payer_company_id in (select payer_company_id from targets)
		group by f.id
	), ar as (
		select a.company_id, sum(a.amount) as balance from ar_invoices a
		where a.property_id = ? and a.status <> 'void' and a.company_id in (select payer_company_id from targets)
		group by a.company_id
	) select f.id as folio_id, a.id as invoice_id, a.number as invoice_number,
		coalesce(c.name, '') as payer,
		coalesce(f.status = 'open' and c.status = 'active' and c.direct_bill_enabled and ob.balance > 0, false) as can_settle,
		coalesce(greatest(0, ar.balance) + coalesce(obt.balance, 0) - c.credit_limit, 0) as over_by,
		array(select n.number from ar_invoices n where n.property_id = f.property_id
			and n.credit_for_invoice_id = a.id and n.status <> 'void' order by n.id) as credit_notes,
		exists (select 1 from e_invoice_submissions e where e.property_id = f.property_id
			and e.status in ('preparing','submitted','valid') and (e.folio_id = f.id or exists (
				select 1 from e_invoice_submission_folios m where m.property_id = e.property_id and m.submission_id = e.id and m.folio_id = f.id
			))) as einvoice_locked
	from targets f left join companies c on c.property_id = f.property_id and c.id = f.payer_company_id
	left join ar_invoices a on a.property_id = f.property_id and a.folio_id = f.id and a.status <> 'void' and a.type = 'invoice'
	left join open_balances ob on ob.id = f.id
	left join lateral (select sum(greatest(b.balance, 0)) as balance from open_balances b where b.payer_company_id = c.id) obt on true
	left join ar on ar.company_id = c.id`, propertyID, ids, propertyID, propertyID)
}
