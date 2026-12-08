package ledger

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/models"
)

const arPaymentUnallocatedExpression = "case when p.voided_at is null then p.amount - allocations.total else 0.00 end"

const arPaymentAllocationJoin = `cross join lateral (select coalesce(sum(a.amount), 0.00) as total from ar_allocations a
	where a.property_id = p.property_id and a.ar_payment_id = p.id and a.reversed_at is null) allocations`

func ArPaymentUnallocated(ctx context.Context, payment models.ArPayment) (numeric.Decimal, error) {
	return db.SelectOne[numeric.Decimal](ctx, "select "+arPaymentUnallocatedExpression+" from ar_payments p "+arPaymentAllocationJoin+
		" where p.property_id = ? and p.id = ?", payment.PropertyID, payment.ID)
}

type ArPaymentView struct {
	models.ArPayment
	Method         string          `json:"method"`
	DisplayNumber  string          `json:"display_number"`
	HasReceipt     bool            `json:"has_receipt"`
	Unallocated    numeric.Decimal `json:"unallocated"`
	HasAllocations bool            `json:"has_allocations"`
	StatusBadge    models.Badge    `json:"status_badge"`
}

func ArPaymentIndex(ctx context.Context, propertyID, companyID int64, offset, limit int) ([]ArPaymentView, error) {
	rows, err := db.Select[ArPaymentView](ctx, `select p.*, m.name as method, allocations.total > 0 as has_allocations,
		`+arPaymentUnallocatedExpression+` as unallocated
		from ar_payments p join payment_methods m on m.property_id = p.property_id and m.id = p.payment_method_id
		`+arPaymentAllocationJoin+`
		where p.property_id = ? and p.company_id = ? order by p.received_on desc, p.id desc limit ? offset ?`, propertyID, companyID, limit, offset)
	for i := range rows {
		rows[i].StatusBadge = rows[i].Status().Badge()
		rows[i].DisplayNumber = rows[i].ArPayment.DisplayNumber()
		rows[i].HasReceipt = rows[i].ReceiptNumber != nil
	}
	return rows, err
}

func FindArPayment(ctx context.Context, propertyID, companyID, paymentID int64) (models.ArPayment, error) {
	return db.SelectOne[models.ArPayment](ctx, "select * from ar_payments where property_id = ? and company_id = ? and id = ?", propertyID, companyID, paymentID)
}

func ArPaymentMethods(ctx context.Context, propertyID int64) ([]models.PaymentMethodConfig, error) {
	methods, err := db.Select[models.PaymentMethodConfig](ctx, "select * from payment_methods where property_id = ? and active and type in ('cash', 'card', 'bank_transfer', 'e_wallet') order by position, id", propertyID)
	return methods, err
}

type ArAllocationView struct {
	models.ArAllocation
	ReceiptNumber *string      `json:"receipt_number"`
	Reference     *string      `json:"-"`
	DisplayNumber string       `json:"display_number"`
	ReceivedOn    date.Date    `json:"received_on"`
	StatusBadge   models.Badge `json:"status_badge"`
}

func ArInvoiceAllocations(ctx context.Context, propertyID, invoiceID int64) ([]ArAllocationView, error) {
	rows, err := db.Select[ArAllocationView](ctx, `select a.*, p.receipt_number, p.reference, p.received_on
		from ar_allocations a join ar_payments p on p.property_id = a.property_id and p.id = a.ar_payment_id
		where a.property_id = ? and a.ar_invoice_id = ? order by a.id desc`, propertyID, invoiceID)
	for i := range rows {
		rows[i].StatusBadge = rows[i].Status().Badge()
		rows[i].DisplayNumber = (models.ArPayment{ReceiptNumber: rows[i].ReceiptNumber, Reference: rows[i].Reference}).DisplayNumber()
	}
	return rows, err
}

type ArReceipt struct {
	models.ArPayment
	Method      string
	CompanyName string
	Receiver    string
}

func FindArReceipt(ctx context.Context, propertyID, companyID, paymentID int64) (ArReceipt, error) {
	return db.SelectOne[ArReceipt](ctx, `select p.*, m.name as method, c.name as company_name, u.name as receiver
		from ar_payments p join companies c on c.property_id = p.property_id and c.id = p.company_id
		join payment_methods m on m.property_id = p.property_id and m.id = p.payment_method_id
		join users u on u.id = p.received_by
		where p.property_id = ? and p.company_id = ? and p.id = ? and p.receipt_number is not null`, propertyID, companyID, paymentID)
}
