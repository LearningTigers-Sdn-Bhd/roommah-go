package reports

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

const CompanyStatementTitle = "Statement of account"

type CompanyStatement struct {
	From           date.Date       `json:"from"`
	To             date.Date       `json:"to"`
	OpeningBalance numeric.Decimal `json:"openingBalance"`
	ClosingBalance numeric.Decimal `json:"closingBalance"`
	Sections       []Section       `json:"sections"`
}

type statementEntry struct {
	Day         date.Date
	Kind        models.ArInvoiceType
	Number      string
	Description string
	Amount      numeric.Decimal
	Migrated    bool
}

func BuildCompanyStatement(ctx context.Context, prop *models.Property, company models.Company, from, to date.Date) (CompanyStatement, error) {
	entries, err := companyStatementEntries(ctx, prop.ID, company.ID, from, to)
	if err != nil {
		return CompanyStatement{}, err
	}
	statement := CompanyStatement{From: from, To: to, OpeningBalance: entries[0].Amount.Round(2)}
	balance := statement.OpeningBalance
	documents := Section{
		Title: "City ledger", Columns: labels("Date|Document|Number|Description|=Amount|=Balance"),
		Rows: make([][]string, 0, len(entries)),
	}
	for _, entry := range entries[1:] {
		balance = balance.Add(entry.Amount).Round(2)
		kind := "Payment"
		if entry.Kind != "" {
			kind = entry.Kind.Label()
		}
		number := entry.Number
		if entry.Migrated {
			number = "Old system · " + number
		}
		documents.Rows = append(documents.Rows, []string{entry.Day.String(), kind, number, entry.Description, entry.Amount.Round(2).String(), balance.String()})
	}
	statement.ClosingBalance = balance
	documents.Totals = []string{"Closing balance", "", "", "", "", balance.String()}
	payments, err := bookingPaymentsSection(ctx, prop.ID, company.ID, from, to)
	if err != nil {
		return CompanyStatement{}, err
	}
	aging, err := arAgingSection(ctx, prop, &company, to)
	if err != nil {
		return CompanyStatement{}, err
	}
	aging.Title, aging.Note, aging.FirstColumnLinks = "AR aging", "As at today’s allocations.", nil
	statement.Sections = []Section{documents, payments, aging}
	for i := range statement.Sections {
		labelMoneyColumns(&statement.Sections[i], prop.Currency)
	}
	return statement, nil
}

func companyStatementEntries(ctx context.Context, propertyID, companyID int64, from, to date.Date) ([]statementEntry, error) {
	return db.Select[statementEntry](ctx, `
		with activity as not materialized (
			select a.id, a.issued_on as day, a.type as kind, a.number, coalesce(a.reason, '') as description, a.amount, a.migrated
			from ar_invoices a where a.property_id = ? and a.company_id = ? and a.status <> ? and a.issued_on <= ?
			union all
			select p.id, p.received_on, '', coalesce(p.receipt_number, p.reference, ''),
				trim(concat_ws(' ', m.name, p.reference)), -p.amount, false
			from ar_payments p join payment_methods m on m.property_id = p.property_id and m.id = p.payment_method_id
			where p.property_id = ? and p.company_id = ? and p.voided_at is null and p.received_on <= ?
		)
		select day, kind, number, description, amount, migrated from (
			select 0 as position, 0::bigint as id, ?::date as day, '' as kind, '' as number,
				'' as description, coalesce(sum(amount), 0.00) as amount, false as migrated
			from activity where day < ?
			union all
			select 1, id, day, kind, number, description, amount, migrated from activity where day >= ?
		) entries order by position, day, number, kind, id
	`, propertyID, companyID, models.ArInvoiceVoid, to, propertyID, companyID, to, from, from, from)
}

func bookingPaymentsSection(ctx context.Context, propertyID, companyID int64, from, to date.Date) (Section, error) {
	sections, err := table(ctx, "Date|Booking|Method|Reference|Document|=Amount", `
		select json_build_array(l.posting_date, coalesce(s.reference, g.reference), coalesce(m.name, p.method),
			p.reference, coalesce(p.receipt_number, p.refund_number),
			case when p.refund_of_id is null then p.amount else -p.amount end)
		from payments p
		join folios f on f.property_id = p.property_id and f.id = p.folio_id
		join folio_lines l on l.folio_id = f.id and l.id = p.folio_line_id
		left join stays s on s.property_id = f.property_id and s.id = f.stay_id
		left join stay_groups g on g.property_id = f.property_id and g.id = coalesce(f.master_stay_group_id, f.third_party_stay_group_id)
		left join payment_methods m on m.property_id = p.property_id and m.id = p.payment_method_id
		where p.property_id = ? and f.payer_company_id = ? and p.status = ? and not p.voided
			and l.posting_date between ? and ?
		order by l.posting_date, p.id
	`, propertyID, companyID, models.PaymentCompleted, from, to)
	if err != nil {
		return Section{}, err
	}
	sections[0].Title = "Payments on bookings"
	return sections[0], nil
}

func CompanyStatementRange(prop *models.Property, rawFrom, rawTo string) (date.Date, date.Date, error) {
	to, err := CityLedgerReportDate(rawTo, prop.BusinessDate, prop.BusinessDate)
	if err != nil {
		return date.Date{}, date.Date{}, err
	}
	from, err := CityLedgerReportDate(rawFrom, core.MonthStart(prop.BusinessDate), prop.BusinessDate)
	if from.After(to) {
		from = to
	}
	return from, to, err
}
