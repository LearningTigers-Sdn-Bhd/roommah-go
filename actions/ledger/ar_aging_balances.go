package ledger

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/models"
)

type ArAgingBalance struct {
	CompanyID   int64
	CompanyName string
	Current     numeric.Decimal
	Days1To30   numeric.Decimal `db:"days_1_to_30"`
	Days31To60  numeric.Decimal `db:"days_31_to_60"`
	Days61To90  numeric.Decimal `db:"days_61_to_90"`
	Over90      numeric.Decimal `db:"over_90"`
	Credit      numeric.Decimal
}

func ArAgingBalances(ctx context.Context, propertyID, companyID int64, asAt date.Date) ([]ArAgingBalance, error) {
	return db.Select[ArAgingBalance](ctx, `
		with company_scope as (
			select id, name, property_id from companies where property_id = ? and (?::bigint = 0 or id = ?)
		), activity as (
			select a.company_id, coalesce(?::date - a.due_on, 0) as days, `+arInvoiceBalanceExpression+` as amount
			from ar_invoices a join company_scope c on c.id = a.company_id and c.property_id = a.property_id
			`+arInvoiceBalanceJoins+`
			where a.type = ? and a.status = ? and `+arInvoiceBalanceExpression+` > 0
			union all
			select p.company_id, null, -(`+arPaymentUnallocatedExpression+`)
			from ar_payments p join company_scope c on c.id = p.company_id and c.property_id = p.property_id
			`+arPaymentAllocationJoin+`
			where p.voided_at is null and `+arPaymentUnallocatedExpression+` > 0
		)
		select c.id as company_id, c.name as company_name,
			coalesce(sum(a.amount) filter (where a.days <= 0), 0.00) as current,
			coalesce(sum(a.amount) filter (where a.days between 1 and 30), 0.00) as days_1_to_30,
			coalesce(sum(a.amount) filter (where a.days between 31 and 60), 0.00) as days_31_to_60,
			coalesce(sum(a.amount) filter (where a.days between 61 and 90), 0.00) as days_61_to_90,
			coalesce(sum(a.amount) filter (where a.days > 90), 0.00) as over_90,
			coalesce(sum(a.amount) filter (where a.days is null), 0.00) as credit
		from company_scope c join activity a on a.company_id = c.id
		group by c.id, c.name order by lower(c.name), c.name, c.id
	`, propertyID, companyID, companyID, asAt, models.ArInvoiceSale, models.ArInvoiceOpen)
}
