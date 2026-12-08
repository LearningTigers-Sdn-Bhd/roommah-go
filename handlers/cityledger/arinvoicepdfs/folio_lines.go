package arinvoicepdfs

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/actions/ledger"
	"app/integrations/pdfdoc"
	"app/models"
)

type chargeGroup struct {
	name  string
	lines []ledger.ArInvoiceLine
}

type chargeGroupKey struct {
	stayID int64
	unit   string
}

func addFolioDocumentLines(ctx context.Context, prop *models.Property, invoice models.ArInvoice, doc *pdfdoc.ArDocument) error {
	reference, err := db.SelectOne[string](ctx, `select coalesce(g.reference,s.reference,'') from folios f
		left join stays s on s.property_id = f.property_id and s.id = f.stay_id
		left join stay_groups g on g.property_id = f.property_id and g.id = coalesce(f.master_stay_group_id,f.third_party_stay_group_id,s.stay_group_id)
		where f.property_id = ? and f.id = ?`, invoice.PropertyID, *invoice.FolioID)
	if err != nil {
		return err
	}
	doc.Reservation = reference
	lines, err := ledger.PrintableArInvoiceLines(ctx, invoice)
	if err != nil {
		return err
	}
	groups, taxes := groupArDocumentLines(lines, doc)
	for _, group := range groups {
		doc.Charges = append(doc.Charges, arChargeTable(group, prop.Currency))
	}
	labels := make([]string, 0, len(taxes))
	for label := range taxes {
		labels = append(labels, label)
	}
	slices.Sort(labels)
	for _, label := range labels {
		doc.TaxRows = append(doc.TaxRows, []string{label, taxes[label].Round(2).String()})
	}
	return nil
}

func groupArDocumentLines(lines []ledger.ArInvoiceLine, doc *pdfdoc.ArDocument) ([]chargeGroup, map[string]numeric.Decimal) {
	var groups []chargeGroup
	index := map[chargeGroupKey]int{}
	taxes := map[string]numeric.Decimal{}
	for _, line := range lines {
		switch line.Kind {
		case models.TransactionTax:
			delta, ok := taxes[line.TaxName]
			if !ok {
				delta = numeric.FromInt(0)
			}
			taxes[line.TaxName] = delta.Add(line.Amount)
			doc.ChargeTotal = doc.ChargeTotal.Add(line.Amount)
		case models.TransactionPayment, models.TransactionRefund:
			amount := line.Amount.Round(2).String()
			if line.Amount.Sign() < 0 {
				amount = "(" + line.Amount.Abs().Round(2).String() + ")"
			}
			method := line.PaymentMethod
			if label := models.PaymentMethod(method).Label(); label != "" {
				method = label
			}
			doc.PaymentRows = append(doc.PaymentRows, []string{line.ServiceDate.String(), line.ReceiptNumber, method, amount})
		default:
			doc.ChargeTotal = doc.ChargeTotal.Add(line.Amount)
			key := chargeGroupKey{unit: line.Unit}
			if line.StayID != nil {
				key.stayID = *line.StayID
			}
			i, ok := index[key]
			if !ok {
				i = len(groups)
				index[key] = i
				name := strings.Trim(strings.Join([]string{line.Unit, line.Guest}, " · "), " ·")
				if name == "" {
					name = "Folio charges"
				}
				groups = append(groups, chargeGroup{name: name})
			}
			groups[i].lines = append(groups[i].lines, line)
		}
	}
	return groups, taxes
}

func arChargeTable(group chargeGroup, currency string) pdfdoc.Table {
	table := pdfdoc.Table{Title: group.name, Columns: []pdfdoc.Column{{Heading: "Date"}, {Heading: "Description"},
		{Heading: "Qty", Numeric: true}, {Heading: "Amount (" + currency + ")", Numeric: true}}}
	for i := 0; i < len(group.lines); {
		line := group.lines[i]
		last, amount, qty := line.ServiceDate, line.Amount, line.Quantity
		i++
		for i < len(group.lines) && canGroupArNight(line, group.lines[i]) && group.lines[i].ServiceDate == last.AddDays(1) {
			last = group.lines[i].ServiceDate
			amount = amount.Add(group.lines[i].Amount)
			qty += group.lines[i].Quantity
			i++
		}
		when := line.ServiceDate.String()
		if last != line.ServiceDate {
			when += " to " + last.String()
		}
		table.Rows = append(table.Rows, []string{when, line.Description, strconv.Itoa(qty), amount.Round(2).String()})
	}
	return table
}

func canGroupArNight(a, b ledger.ArInvoiceLine) bool {
	return core.DerefString(a.SourceType) == "stay_night" && core.DerefString(b.SourceType) == "stay_night" &&
		a.Description == b.Description && a.Unit == b.Unit && a.UnitAmount.Equal(b.UnitAmount)
}
