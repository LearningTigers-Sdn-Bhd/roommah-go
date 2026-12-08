package ledger

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/models"
)

const arInvoiceBalanceExpression = "a.amount + credits.total - allocations.total"

const arInvoiceBalanceJoins = `
	cross join lateral (select coalesce(sum(n.amount), 0.00) as total from ar_invoices n
		where n.property_id = a.property_id and n.credit_for_invoice_id = a.id and n.status <> 'void') credits
	cross join lateral (select coalesce(sum(x.amount), 0.00) as total from ar_allocations x
		where x.property_id = a.property_id and x.ar_invoice_id = a.id and x.reversed_at is null) allocations`

func arInvoiceBalance(ctx context.Context, invoice models.ArInvoice) (numeric.Decimal, error) {
	return db.SelectOne[numeric.Decimal](ctx, "select "+arInvoiceBalanceExpression+
		" from ar_invoices a "+arInvoiceBalanceJoins+" where a.property_id = ? and a.id = ?", invoice.PropertyID, invoice.ID)
}

func hasActiveArAllocations(ctx context.Context, invoice models.ArInvoice) (bool, error) {
	return db.SelectOne[bool](ctx, `select exists (select 1 from ar_allocations
		where property_id = ? and ar_invoice_id = ? and reversed_at is null)`, invoice.PropertyID, invoice.ID)
}

type ArInvoiceOutstanding struct {
	models.ArInvoice
	Balance numeric.Decimal `json:"balance"`
}

func OpenArInvoices(ctx context.Context, propertyID, companyID int64) ([]ArInvoiceOutstanding, error) {
	return arInvoiceBalances(ctx, propertyID, companyID, "and a.status = 'open'")
}

func arInvoiceBalances(ctx context.Context, propertyID, companyID int64, filter string, args ...any) ([]ArInvoiceOutstanding, error) {
	return db.Select[ArInvoiceOutstanding](ctx, "select a.*, "+arInvoiceBalanceExpression+" as balance from ar_invoices a "+
		arInvoiceBalanceJoins+" where a.property_id = ? and a.company_id = ? and a.type = 'invoice' "+
		filter+" order by a.due_on, a.id", append([]any{propertyID, companyID}, args...)...)
}

// Allocations reduce invoice balances and unallocated payments by the same amount.
const companyArBalanceJoin = `left join lateral (
	select coalesce((select sum(a.amount) from ar_invoices a
		where a.property_id = c.property_id and a.company_id = c.id and a.status <> 'void'), 0.00)
		- coalesce((select sum(p.amount) from ar_payments p
		where p.property_id = c.property_id and p.company_id = c.id and p.voided_at is null), 0.00) as balance
) ar on true`

func CompanyArBalance(ctx context.Context, propertyID, companyID int64) (numeric.Decimal, error) {
	return db.SelectOne[numeric.Decimal](ctx, "select ar.balance from companies c "+companyArBalanceJoin+
		" where c.property_id = ? and c.id = ?", propertyID, companyID)
}
