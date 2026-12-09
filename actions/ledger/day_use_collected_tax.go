package ledger

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/actions/access"
	"app/models"
)

func CollectedDayUseTaxes(ctx context.Context, p *models.Property, stay models.Stay) (numeric.Decimal, error) {
	posted, err := db.SelectOne[bool](ctx, `
		select exists(select 1 from folio_lines l join folios f on f.id = l.folio_id
			where f.property_id = ? and f.stay_id = ? and l.idempotency_key = ?)
	`, p.ID, stay.ID, dayUseKey(stay.ID))
	if err != nil || posted {
		return numeric.Decimal{}, err
	}
	room, inclusions, err := prepareDayUseSplitTx(ctx, p, stay)
	if err != nil {
		return numeric.Decimal{}, err
	}
	taxes, err := TaxesForStay(ctx, p, stay)
	if err != nil {
		return numeric.Decimal{}, err
	}
	total, err := collectedChargeTax(room, taxes)
	if err != nil {
		return numeric.Decimal{}, err
	}
	for _, inclusion := range inclusions {
		due, err := collectedChargeTax(inclusion.line.Amount, inclusion.taxes)
		if err != nil {
			return numeric.Decimal{}, err
		}
		total = total.Add(due)
	}
	return total.Round(2), nil
}

func collectedChargeTax(amount numeric.Decimal, taxes []models.Tax) (numeric.Decimal, error) {
	calculated, err := access.CalculateTaxes(amount, 1, taxes)
	if err != nil {
		return numeric.Decimal{}, err
	}
	var due numeric.Decimal
	for _, tax := range taxes {
		if !tax.CollectAtCheckIn {
			continue
		}
		for _, component := range calculated.Taxes {
			if tax.ID == component.TaxID {
				due = due.Add(component.Amount)
			}
		}
	}
	return due, nil
}
