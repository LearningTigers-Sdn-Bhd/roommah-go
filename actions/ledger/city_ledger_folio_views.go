package ledger

import (
	"context"
	"fmt"

	"go.laravel.com/db"

	"app/models"
)

type CityLedgerFolioView struct {
	FolioID        int64    `json:"-"`
	InvoiceID      *int64   `json:"invoice_id"`
	InvoiceNumber  *string  `json:"invoice_number"`
	CanSettle      bool     `json:"can_settle"`
	EInvoiceLocked bool     `json:"einvoice_locked"`
	HasAllocations bool     `json:"has_allocations"`
	CreditNotes    []string `json:"credit_notes"`
	Warning        string   `json:"warning"`
	Payer          string   `json:"-"`
	PayerCompanyID *int64   `json:"-"`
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
	if err != nil {
		return nil, err
	}
	companyIDs := make([]int64, 0, len(rows))
	for _, row := range rows {
		if row.CanSettle && row.PayerCompanyID != nil {
			companyIDs = append(companyIDs, *row.PayerCompanyID)
		}
	}
	credit, err := CompanyCreditExposures(ctx, prop.ID, companyIDs)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		if row.CanSettle && row.PayerCompanyID != nil {
			row.Warning = cityLedgerCreditWarning(row.Payer, prop.Currency, credit[*row.PayerCompanyID])
		}
		byID[row.FolioID] = row
	}
	return byID, nil
}

func cityLedgerCreditWarning(payer, currency string, exposure CreditExposure) string {
	if !exposure.OverLimit {
		return ""
	}
	return fmt.Sprintf("%s is over its credit limit by %s %s. The invoice is still issued.", payer, currency, exposure.Headroom.Neg().Round(2))
}

func cityLedgerFolioRows(ctx context.Context, propertyID int64, ids []int64) ([]CityLedgerFolioView, error) {
	return db.Select[CityLedgerFolioView](ctx, `with targets as (
		select * from folios where property_id = ? and id = any(?)
	) select f.id as folio_id, a.id as invoice_id, a.number as invoice_number,
		coalesce(c.name, '') as payer, c.id as payer_company_id,
		coalesce(f.status = 'open' and c.status = 'active' and c.direct_bill_enabled and ob.balance > 0, false) as can_settle,
		array(select n.number from ar_invoices n where n.property_id = f.property_id
			and n.credit_for_invoice_id = a.id and n.status <> 'void' order by n.id) as credit_notes,
		exists (select 1 from ar_allocations x where x.property_id = f.property_id
			and x.ar_invoice_id = a.id and x.reversed_at is null) as has_allocations,
		exists (select 1 from e_invoice_submissions e where e.property_id = f.property_id
			and e.status in ('preparing','submitted','valid') and (e.folio_id = f.id or exists (
				select 1 from e_invoice_submission_folios m where m.property_id = e.property_id and m.submission_id = e.id and m.folio_id = f.id
			))) as einvoice_locked
	from targets f left join companies c on c.property_id = f.property_id and c.id = f.payer_company_id
	left join ar_invoices a on a.property_id = f.property_id and a.folio_id = f.id and a.status <> 'void' and a.type = 'invoice'
	left join lateral (select sum(l.amount) as balance from folio_lines l where l.folio_id = f.id) ob on true
	`, propertyID, ids)
}
