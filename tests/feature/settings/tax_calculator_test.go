package settings_test

import (
	"errors"
	"testing"

	"go.laravel.com/numeric"

	"app/actions/access"
	"app/models"
)

func TestExclusiveServiceTaxMatchesEstatellNumbers(t *testing.T) {
	sst := models.Tax{
		ID:       1,
		Name:     "Service Tax 8%",
		Code:     "SST8",
		RateType: models.TaxRatePercent,
		Rate:     numeric.MustParse("8.00"),
		Enabled:  true,
	}

	cases := []struct {
		name    string
		entered string
		net     string
		tax     string
		gross   string
	}{
		{name: "RM 300 night", entered: "300.00", net: "300.00", tax: "24.00", gross: "324.00"},
		{name: "RM 250 night", entered: "250.00", net: "250.00", tax: "20.00", gross: "270.00"},
		{name: "RM 226.80 discounted night", entered: "226.80", net: "226.80", tax: "18.14", gross: "244.94"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res, err := access.CalculateTaxes(numeric.MustParse(tc.entered), 1, []models.Tax{sst})
			if err != nil {
				t.Fatal(err)
			}
			if res.Net.String() != tc.net || res.Gross.String() != tc.gross {
				t.Fatalf("got net=%s gross=%s, want net=%s gross=%s", res.Net, res.Gross, tc.net, tc.gross)
			}
			if len(res.Taxes) != 1 || res.Taxes[0].Amount.String() != tc.tax {
				t.Fatalf("got tax=%v, want %s", res.Taxes, tc.tax)
			}
		})
	}
}

func TestInclusivePercentTaxExtractsFromGross(t *testing.T) {
	sst := models.Tax{
		ID:          1,
		Name:        "Inclusive SST 8%",
		Code:        "SST8",
		RateType:    models.TaxRatePercent,
		Rate:        numeric.MustParse("8.00"),
		IsInclusive: true,
		Enabled:     true,
	}

	res, err := access.CalculateTaxes(numeric.MustParse("108.00"), 1, []models.Tax{sst})
	if err != nil {
		t.Fatal(err)
	}
	if res.Net.String() != "100.00" || res.Gross.String() != "108.00" {
		t.Fatalf("got net=%s gross=%s, want 100.00 / 108.00", res.Net, res.Gross)
	}
	if len(res.Taxes) != 1 || res.Taxes[0].Amount.String() != "8.00" {
		t.Fatalf("got tax=%v, want 8.00", res.Taxes)
	}
}

func TestFlatTaxMultipliesByQuantityAndRefusesExcessiveInclusiveFlat(t *testing.T) {
	tourism := models.Tax{
		ID:       2,
		Name:     "Tourism Tax",
		Code:     "TTX",
		RateType: models.TaxRateFlat,
		Rate:     numeric.MustParse("10.00"),
		Enabled:  true,
	}

	res, err := access.CalculateTaxes(numeric.MustParse("200.00"), 2, []models.Tax{tourism})
	if err != nil {
		t.Fatal(err)
	}
	if res.Gross.String() != "220.00" || res.Taxes[0].Amount.String() != "20.00" {
		t.Fatalf("got gross=%s tax=%s, want 220.00 / 20.00", res.Gross, res.Taxes[0].Amount)
	}

	tooBig := models.Tax{
		ID:          3,
		Name:        "Flat fee",
		Code:        "FEE",
		RateType:    models.TaxRateFlat,
		Rate:        numeric.MustParse("50.00"),
		IsInclusive: true,
		Enabled:     true,
	}
	_, err = access.CalculateTaxes(numeric.MustParse("30.00"), 1, []models.Tax{tooBig})
	if !errors.Is(err, access.ErrInclusiveTaxExceedsAmount) {
		t.Fatalf("expected ErrInclusiveTaxExceedsAmount, got %v", err)
	}
}
