package actions

import (
	"errors"

	"go.laravel.com/numeric"

	"app/models"
)

var ErrInclusiveTaxExceedsAmount = errors.New("inclusive flat tax exceeds entered amount")

type TaxComponent struct {
	TaxID       int64
	Name        string
	Code        string
	Amount      numeric.Decimal
	IsInclusive bool
}

type TaxResult struct {
	Net   numeric.Decimal
	Taxes []TaxComponent
	Gross numeric.Decimal
}

func CalculateTaxes(entered numeric.Decimal, quantity int, taxes []models.Tax) (TaxResult, error) {
	qty := numeric.FromInt(int64(quantity))
	hundred := numeric.FromInt(100)

	remaining := entered.Round(2)
	var inclFlat []TaxComponent
	var inclPctTaxes []models.Tax
	var exclTaxes []models.Tax
	inclPctSum := numeric.MustParse("0.00")

	for _, tax := range taxes {
		if !tax.Enabled {
			continue
		}
		switch {
		case tax.IsInclusive && tax.RateType == models.TaxRateFlat:
			amt := tax.Rate.Mul(qty).Round(2)
			remaining = remaining.Sub(amt)
			inclFlat = append(inclFlat, TaxComponent{TaxID: tax.ID, Name: tax.Name, Code: tax.Code, Amount: amt, IsInclusive: true})
		case tax.IsInclusive && tax.RateType == models.TaxRatePercent:
			inclPctSum = inclPctSum.Add(tax.Rate)
			inclPctTaxes = append(inclPctTaxes, tax)
		default:
			exclTaxes = append(exclTaxes, tax)
		}
	}

	if remaining.Sign() < 0 {
		return TaxResult{}, ErrInclusiveTaxExceedsAmount
	}

	net, inclPct := extractInclusivePercent(remaining, inclPctSum, inclPctTaxes, hundred)
	components := append(inclFlat, inclPct...)
	gross := entered.Round(2)

	for _, tax := range exclTaxes {
		amt := calculateExclusiveTax(net, qty, tax, hundred)
		components = append(components, TaxComponent{TaxID: tax.ID, Name: tax.Name, Code: tax.Code, Amount: amt})
		gross = gross.Add(amt)
	}

	return TaxResult{Net: net.Round(2), Taxes: components, Gross: gross.Round(2)}, nil
}

func extractInclusivePercent(remaining, rateSum numeric.Decimal, taxes []models.Tax, hundred numeric.Decimal) (numeric.Decimal, []TaxComponent) {
	if len(taxes) == 0 {
		return remaining.Round(2), nil
	}

	divisor := numeric.FromInt(1).Add(rateSum.Div(hundred, 6))
	net := remaining.Div(divisor, 2)
	totalTax := remaining.Sub(net).Round(2)

	allocated := numeric.MustParse("0.00")
	components := make([]TaxComponent, 0, len(taxes))
	for i, tax := range taxes {
		amt := net.Mul(tax.Rate).Div(hundred, 2)
		if i == len(taxes)-1 {
			amt = totalTax.Sub(allocated).Round(2)
		}
		allocated = allocated.Add(amt)
		components = append(components, TaxComponent{TaxID: tax.ID, Name: tax.Name, Code: tax.Code, Amount: amt, IsInclusive: true})
	}

	return net, components
}

func calculateExclusiveTax(net, qty numeric.Decimal, tax models.Tax, hundred numeric.Decimal) numeric.Decimal {
	if tax.RateType == models.TaxRateFlat {
		return tax.Rate.Mul(qty).Round(2)
	}

	return net.Mul(tax.Rate).Div(hundred, 2)
}
