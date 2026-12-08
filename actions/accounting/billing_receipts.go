package accounting

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/integrations/bukku"
	"app/models"
)

type billingReceipt struct {
	models.ArPayment
	Code    string
	Account *string
}

type billingReceiptLink struct {
	PaymentID int64
	TargetID  int64
	Amount    numeric.Decimal
}

type billingPlan struct {
	target   billingTarget
	document models.AccountingDocument
}

func (s *billingSync) prepareReceipts(ctx context.Context) ([]billingPlan, error) {
	payments, err := db.Select[billingReceipt](ctx, `
		select p.*, t.code, t.gl_account_code account from ar_payments p
		join payment_methods m on m.property_id = p.property_id and m.id = p.payment_method_id
		join transaction_codes t on t.property_id = m.property_id and t.id = m.transaction_code_id
		where p.property_id = ? and p.receipt_number is not null and p.received_on >= ?
			and (exists (select 1 from ar_allocations a where a.property_id = p.property_id and a.ar_payment_id = p.id and a.reversed_at is null)
				or exists (select 1 from accounting_documents d where d.property_id = p.property_id and d.ar_payment_id = p.id and d.provider = ?))
		order by p.id
	`, s.property.ID, *s.connection.CompanyBillingSince, billingProvider)
	if err != nil || len(payments) == 0 {
		return nil, err
	}
	links, err := s.receiptLinks(ctx)
	if err != nil {
		return nil, err
	}
	var plans []billingPlan
	for _, payment := range payments {
		target := payment.target(links[payment.ID])
		doc, err := s.prepareDocument(ctx, target)
		if err != nil {
			return nil, err
		}
		if doc.ID != 0 {
			plans = append(plans, billingPlan{target, doc})
		}
	}
	return plans, nil
}

func (s *billingSync) receiptLinks(ctx context.Context) (map[int64][]bukku.SaleLink, error) {
	rows, err := db.Select[billingReceiptLink](ctx, `
		select a.ar_payment_id payment_id, d.external_id::bigint target_id, sum(a.amount) amount
		from ar_allocations a
		join ar_invoices i on i.property_id = a.property_id and i.id = a.ar_invoice_id
		join accounting_documents d on d.property_id = a.property_id and d.ar_invoice_id = a.ar_invoice_id
		where a.property_id = ? and a.reversed_at is null and i.status <> 'void'
			and d.provider = ? and d.kind = 'invoice' and d.status = 'pushed' and d.company_digest = ?
		group by a.ar_payment_id, d.external_id order by a.ar_payment_id, target_id
	`, s.property.ID, billingProvider, s.digest)
	if err != nil {
		return nil, err
	}
	links := make(map[int64][]bukku.SaleLink)
	for _, row := range rows {
		links[row.PaymentID] = append(links[row.PaymentID], bukku.SaleLink{TargetID: row.TargetID, Amount: row.Amount})
	}
	return links, nil
}

func (p billingReceipt) target(links []bukku.SaleLink) billingTarget {
	var sum numeric.Decimal
	for _, link := range links {
		sum = sum.Add(link.Amount)
	}
	return billingTarget{kind: models.AccountingReceipt, paymentID: &p.ID, companyID: p.CompanyID,
		number: *p.ReceiptNumber, date: p.ReceivedOn, description: "City ledger receipt " + *p.ReceiptNumber,
		amount: sum, links: links, code: p.Code, account: p.Account, wanted: p.VoidedAt == nil && len(links) > 0}
}
