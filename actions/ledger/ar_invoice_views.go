package ledger

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/models"
)

type ArInvoiceView struct {
	models.ArInvoice
	CompanyName    string           `json:"company_name"`
	ParentNumber   *string          `json:"parent_number"`
	AllocatedTotal numeric.Decimal  `json:"allocated_total"`
	CreditTotal    numeric.Decimal  `json:"credit_total"`
	Balance        *numeric.Decimal `json:"balance"`
	StatusBadge    models.Badge     `json:"status_badge"`
	TypeLabel      string           `json:"type_label"`
	Overdue        bool             `json:"overdue"`
}

type ArInvoiceFilters struct {
	Search string                 `json:"search"`
	Type   models.ArInvoiceType   `json:"type"`
	Status models.ArInvoiceStatus `json:"status"`
}

const arInvoiceViewSelect = `select a.*, c.name as company_name, parent.number as parent_number,
	credits.total as credit_total, allocations.total as allocated_total,
	case when a.type = 'invoice' then ` + arInvoiceBalanceExpression + ` end as balance
	from ar_invoices a join companies c on c.property_id = a.property_id and c.id = a.company_id
	left join ar_invoices parent on parent.property_id = a.property_id and parent.id = a.credit_for_invoice_id
	` + arInvoiceBalanceJoins

func ArInvoiceIndex(ctx context.Context, prop *models.Property, filter ArInvoiceFilters, offset, limit int) ([]ArInvoiceView, error) {
	search := "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(strings.TrimSpace(filter.Search)) + "%"
	rows, err := db.Select[ArInvoiceView](ctx, arInvoiceViewSelect+` where a.property_id = ?
		and (a.number ilike ? or c.name ilike ?) and (? = '' or a.type = ?) and (? = '' or a.status = ?)
		order by a.issued_on desc, a.id desc limit ? offset ?`, prop.ID, search, search,
		filter.Type, filter.Type, filter.Status, filter.Status, limit, offset)
	for i := range rows {
		decorateArInvoice(prop, &rows[i])
	}
	return rows, err
}

func FindArInvoice(ctx context.Context, prop *models.Property, invoiceID int64) (ArInvoiceView, error) {
	invoice, err := db.SelectOne[ArInvoiceView](ctx, arInvoiceViewSelect+` where a.property_id = ? and a.id = ?`, prop.ID, invoiceID)
	decorateArInvoice(prop, &invoice)
	return invoice, err
}

func PortalArInvoices(ctx context.Context, propertyID, companyID int64, offset int) ([]ArInvoiceOutstanding, error) {
	return db.Select[ArInvoiceOutstanding](ctx, "select a.*, "+arInvoiceBalanceExpression+" as balance from ar_invoices a "+
		arInvoiceBalanceJoins+" where a.property_id = ? and a.company_id = ? and a.type = 'invoice' and a.status <> 'void' "+
		"order by a.issued_on desc, a.id desc limit 51 offset ?", propertyID, companyID, offset)
}

func FindPortalArInvoice(ctx context.Context, prop *models.Property, companyID, invoiceID int64) (ArInvoiceView, error) {
	return db.SelectOne[ArInvoiceView](ctx, arInvoiceViewSelect+
		` where a.property_id = ? and a.company_id = ? and a.id = ? and a.status <> 'void'`, prop.ID, companyID, invoiceID)
}

func decorateArInvoice(prop *models.Property, doc *ArInvoiceView) {
	doc.StatusBadge, doc.TypeLabel = doc.Status.Badge(), doc.Type.Label()
	doc.Overdue = doc.Status == models.ArInvoiceOpen && doc.DueOn != nil && doc.DueOn.Before(prop.BusinessDate)
}

func ArInvoiceCreditNotes(ctx context.Context, prop *models.Property, invoiceID int64) ([]ArInvoiceView, error) {
	rows, err := db.Select[ArInvoiceView](ctx, `select a.* from ar_invoices a where property_id = ? and credit_for_invoice_id = ? order by id desc`, prop.ID, invoiceID)
	for i := range rows {
		decorateArInvoice(prop, &rows[i])
	}
	return rows, err
}

type ArInvoiceLine struct {
	models.FolioLine
	StayID        *int64 `json:"-"`
	Unit          string `json:"unit"`
	Guest         string `json:"guest"`
	TaxName       string `json:"tax_name"`
	ReceiptNumber string `json:"receipt_number"`
	PaymentMethod string `json:"payment_method"`
}

func ArInvoiceLines(ctx context.Context, invoice models.ArInvoice, offset, limit int) ([]ArInvoiceLine, error) {
	return loadArInvoiceLines(ctx, invoice, offset, limit, false)
}

func PrintableArInvoiceLines(ctx context.Context, invoice models.ArInvoice) ([]ArInvoiceLine, error) {
	return loadArInvoiceLines(ctx, invoice, 0, 0, true)
}

func loadArInvoiceLines(ctx context.Context, invoice models.ArInvoice, offset, limit int, printable bool) ([]ArInvoiceLine, error) {
	return db.Select[ArInvoiceLine](ctx, `select l.*, s.id as stay_id, coalesce(u.name, ut.name, '') as unit,
		coalesce(g.name, '') as guest, coalesce(t.name, l.description) as tax_name,
		coalesce(p.receipt_number, p.refund_number, '') as receipt_number, coalesce(pm.name, p.method, '') as payment_method
	from folios f join folio_lines settlement on settlement.folio_id = f.id
		and settlement.source_type = 'city_ledger' and settlement.source_id = ? and settlement.reversal_of_id is null
	join folio_lines l on l.folio_id = f.id and l.id < settlement.id
	left join folio_lines parent on parent.id = l.parent_line_id
	left join stay_nights n on n.id = coalesce(parent.source_id,l.source_id) and coalesce(parent.source_type,l.source_type) = 'stay_night'
	left join stay_add_ons a on a.id = coalesce(parent.source_id,l.source_id) and coalesce(parent.source_type,l.source_type) = 'stay_add_on'
	left join stays s on s.property_id = f.property_id and s.id = coalesce(n.stay_id, a.stay_id,
		case when coalesce(parent.source_type,l.source_type) = 'stay' then coalesce(parent.source_id,l.source_id) end, f.stay_id)
	left join units u on u.property_id = f.property_id and u.id = coalesce(n.unit_id,s.unit_id)
	left join unit_types ut on ut.property_id = f.property_id and ut.id = s.unit_type_id
	left join guests g on g.property_id = f.property_id and g.id = s.guest_id
	left join taxes t on t.property_id = f.property_id and t.id = l.tax_id
	left join payments p on p.property_id = f.property_id and p.folio_line_id = l.id
	left join payment_methods pm on pm.property_id = f.property_id and pm.id = p.payment_method_id
	where f.property_id = ? and f.id = ? and l.source_type is distinct from 'city_ledger'
		and (not ? or (l.reversal_of_id is null and not exists (
			select 1 from folio_lines r where r.folio_id = f.id and r.reversal_of_id = l.id and r.id < settlement.id
		)))
	order by case when ? then l.service_date end, l.id offset ? limit nullif(?,0)`,
		invoice.ID, invoice.PropertyID, invoice.FolioID, printable, printable, offset, limit)
}
