package portal

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/actions/ledger"
	"app/models"
)

type InvoiceRow struct {
	ID       int64           `json:"id"`
	Number   string          `json:"number"`
	IssuedOn date.Date       `json:"issued_on"`
	DueOn    *date.Date      `json:"due_on"`
	Amount   numeric.Decimal `json:"amount"`
	Balance  numeric.Decimal `json:"balance"`
	HasPDF   bool            `json:"has_pdf"`
	Status   string          `json:"status"`
}

func InvoiceRows(invoices []ledger.ArInvoiceOutstanding) []InvoiceRow {
	rows := make([]InvoiceRow, 0, len(invoices))
	for _, inv := range invoices {
		rows = append(rows, InvoiceRow{inv.ID, inv.Number, inv.IssuedOn, inv.DueOn,
			inv.Amount, inv.Balance, !inv.Migrated, inv.Status.Badge().Label})
	}
	return rows
}

type BalanceSummary struct {
	Balance numeric.Decimal `json:"balance"`
	Overdue numeric.Decimal `json:"overdue"`
	Credit  numeric.Decimal `json:"credit"`
}

func InvoiceSummary(invoices []ledger.ArInvoiceOutstanding, today date.Date) BalanceSummary {
	var summary BalanceSummary
	for _, invoice := range invoices {
		summary.Balance = summary.Balance.Add(invoice.Balance)
		if invoice.DueOn != nil && invoice.DueOn.Before(today) {
			summary.Overdue = summary.Overdue.Add(invoice.Balance)
		}
	}
	return summary
}

func StatementSummary(ctx context.Context, prop models.Property, companyID int64) (BalanceSummary, error) {
	var summary BalanceSummary
	balance, err := ledger.CompanyArBalance(ctx, prop.ID, companyID)
	if err != nil {
		return summary, err
	}
	aging, err := ledger.ArAgingBalances(ctx, prop.ID, companyID, prop.BusinessDate)
	if err != nil {
		return summary, err
	}
	summary.Balance = balance
	if len(aging) > 0 {
		a := aging[0]
		summary.Overdue = a.Days1To30.Add(a.Days31To60).Add(a.Days61To90).Add(a.Over90)
		summary.Credit = a.Credit.Neg()
	}
	return summary, nil
}

type PaymentRow struct {
	SlipID     *int64          `json:"slip_id"`
	ID         int64           `json:"id"`
	Number     *string         `json:"number"`
	ReceivedOn date.Date       `json:"received_on"`
	Amount     numeric.Decimal `json:"amount"`
	Reference  *string         `json:"reference"`
}

func PaymentRows(ctx context.Context, propertyID, companyID int64, offset int) ([]PaymentRow, error) {
	return db.Select[PaymentRow](ctx, `select p.id, p.receipt_number as number, p.received_on, p.amount, p.reference, proof.id as slip_id
		from ar_payments p
		left join lateral (select id from payment_proofs where property_id = p.property_id
			and company_id = p.company_id and ar_payment_id = p.id limit 1) proof on true
		where p.property_id = ? and p.company_id = ? and p.voided_at is null
		order by p.received_on desc, p.id desc limit 51 offset ?`, propertyID, companyID, offset)
}
