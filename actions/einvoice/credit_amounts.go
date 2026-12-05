package einvoice

import (
	"fmt"
	"slices"

	"go.laravel.com/numeric"

	"app/actions/core"
)

type creditBucket struct {
	code string
	rate *numeric.Decimal
	net  numeric.Decimal
	tax  numeric.Decimal
}

func balances(original []saleLine, notes [][]saleLine) (buckets []creditBucket, levies []taxPart) {
	buckets, levies = applyCreditLines(buckets, levies, original, false)
	for _, note := range notes {
		buckets, levies = applyCreditLines(buckets, levies, note, true)
	}
	return buckets, levies
}

func applyCreditLines(buckets []creditBucket, levies []taxPart, lines []saleLine, subtract bool) ([]creditBucket, []taxPart) {
	sign := numeric.FromInt(1)
	if subtract {
		sign = sign.Neg()
	}
	for _, line := range lines {
		unallocated := line.Net
		for _, part := range line.Taxes {
			switch part.Code {
			case "02", "E":
				buckets = addCreditBucket(buckets, part.Code, part.Rate, part.Basis.Mul(sign), part.Amount.Mul(sign))
				unallocated = unallocated.Sub(part.Basis)
			default:
				part.Basis, part.Amount = part.Basis.Mul(sign), part.Amount.Mul(sign)
				levies = mergeTax(levies, part, true)
			}
		}
		if !unallocated.IsZero() {
			buckets = addCreditBucket(buckets, "E", nil, unallocated.Mul(sign), numeric.Decimal{})
		}
	}
	return buckets, levies
}

func addCreditBucket(buckets []creditBucket, code string, rate *numeric.Decimal, net, tax numeric.Decimal) []creditBucket {
	i := slices.IndexFunc(buckets, func(b creditBucket) bool { return b.code == code && equalRate(b.rate, rate) })
	if i < 0 {
		return append(buckets, creditBucket{code, rate, net, tax})
	}
	buckets[i].net, buckets[i].tax = buckets[i].net.Add(net), buckets[i].tax.Add(tax)
	return buckets
}

func noteLines(request numeric.Decimal, original []saleLine, notes [][]saleLine, description string) ([]saleLine, error) {
	buckets, levies := balances(original, notes)
	var eligible, flat numeric.Decimal
	weights := make([]core.WeightBucket, len(buckets))
	for i, b := range buckets {
		balance := b.net.Add(b.tax)
		eligible = eligible.Add(balance)
		weights[i] = core.WeightBucket{ID: int64(i), Weight: core.DecimalToCents(balance)}
	}
	for _, levy := range levies {
		flat = flat.Add(levy.Amount)
	}
	max := eligible.Add(flat)
	if request.Sign() <= 0 || !request.Equal(request.Round(2)) || request.Cmp(max) > 0 {
		return nil, fmt.Errorf("%w Available: %s.", ErrNothingToCredit, max.Round(2))
	}
	full := request.Equal(max)
	if !full && request.Cmp(eligible) > 0 {
		return nil, fmt.Errorf("%w Enter at most %s, or credit the full %s including fixed taxes.", ErrNothingToCredit, eligible.Round(2), max.Round(2))
	}
	shares := core.AllocateCentsLargestRemainder(core.DecimalToCents(request), weights)
	var lines []saleLine
	for i, b := range buckets {
		net, tax := creditAmounts(b, core.CentsToDecimal(shares[int64(i)]), full)
		if !net.Add(tax).IsZero() {
			lines = append(lines, saleLine{Name: description, Net: net, Taxes: []taxPart{{b.code, b.rate, net, tax}}})
		}
	}
	if full && !flat.IsZero() {
		if len(lines) == 0 {
			lines = append(lines, saleLine{Name: description})
		}
		for _, levy := range levies {
			if !levy.Amount.IsZero() {
				lines[0].Taxes = append(lines[0].Taxes, levy)
			}
		}
	}
	return lines, nil
}

func creditAmounts(b creditBucket, portion numeric.Decimal, full bool) (net, tax numeric.Decimal) {
	gross := b.net.Add(b.tax)
	if full || portion.Equal(gross) {
		return b.net, b.tax
	}
	if !portion.IsZero() && !gross.IsZero() {
		tax = portion.Mul(b.tax).Div(gross, 2)
		net = portion.Sub(tax)
	}
	return net, tax
}
