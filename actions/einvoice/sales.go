package einvoice

import (
	"context"
	"strings"

	"go.laravel.com/numeric"

	"app/actions/ledger"
	"app/models"
)

type taxPart struct {
	Code   string
	Rate   *numeric.Decimal
	Basis  numeric.Decimal
	Amount numeric.Decimal
}

type saleLine struct {
	Name  string
	Net   numeric.Decimal
	Taxes []taxPart
}

func saleLines(ctx context.Context, p *models.Property, folio models.Folio) ([]saleLine, error) {
	posted, err := ledger.EInvoiceLines(ctx, p.ID, folio.ID)
	if err != nil {
		return nil, err
	}
	lines, index := saleCharges(posted)
	for _, entry := range posted {
		if entry.Kind != "tax" {
			continue
		}
		part := taxPart{Code: lhdnTaxCode(deref(entry.TaxCode)), Amount: entry.Amount}
		if part.Code == "02" && deref(entry.RateType) == "percent" {
			part.Rate = entry.Rate
		}
		if entry.ParentLineID != nil {
			if i, ok := index[*entry.ParentLineID]; ok {
				part.Basis = lines[i].Net
				lines[i].Taxes = mergeTax(lines[i].Taxes, part, true)
				continue
			}
		}
		lines = append(lines, saleLine{Name: entry.Description, Taxes: []taxPart{part}})
	}
	for i := range lines {
		if len(lines[i].Taxes) == 0 {
			lines[i].Taxes = []taxPart{{Code: "E", Basis: lines[i].Net}}
		}
	}
	return lines, nil
}

func saleCharges(posted []ledger.EInvoiceLine) ([]saleLine, map[int64]int) {
	lines := make([]saleLine, 0, len(posted))
	index := make(map[int64]int, len(posted))
	for _, entry := range posted {
		if entry.Kind != "tax" && entry.ParentLineID == nil {
			index[entry.ID] = len(lines)
			lines = append(lines, saleLine{Name: entry.Description, Net: entry.Amount})
		}
	}
	for _, entry := range posted {
		if entry.Kind == "tax" || entry.ParentLineID == nil {
			continue
		}
		if i, ok := index[*entry.ParentLineID]; ok {
			lines[i].Net = lines[i].Net.Add(entry.Amount)
		} else {
			lines = append(lines, saleLine{Name: entry.Description, Net: entry.Amount})
		}
	}
	return lines, index
}

func lhdnTaxCode(code string) string {
	switch strings.ToUpper(code) {
	case "SST":
		return "02"
	case "TTX", "TOURISM_TAX":
		return "03"
	default:
		return "06"
	}
}

func mergeTax(parts []taxPart, incoming taxPart, sameRate bool) []taxPart {
	for i, part := range parts {
		if part.Code == incoming.Code && (!sameRate || equalRate(part.Rate, incoming.Rate)) {
			parts[i].Basis = part.Basis.Add(incoming.Basis)
			parts[i].Amount = part.Amount.Add(incoming.Amount)
			return parts
		}
	}
	if !sameRate {
		incoming.Rate = nil
	}
	return append(parts, incoming)
}

func equalRate(a, b *numeric.Decimal) bool {
	return (a == nil && b == nil) || (a != nil && b != nil && a.Equal(*b))
}

func totals(lines []saleLine) (net, taxes numeric.Decimal) {
	for _, line := range lines {
		net = net.Add(line.Net)
		for _, part := range line.Taxes {
			taxes = taxes.Add(part.Amount)
		}
	}
	return net.Round(2), taxes.Round(2)
}

func consolidateLine(name string, sale []saleLine) saleLine {
	line := saleLine{Name: name}
	for _, item := range sale {
		line.Net = line.Net.Add(item.Net)
		for _, tax := range item.Taxes {
			line.Taxes = mergeTax(line.Taxes, tax, true)
		}
	}
	return line
}
