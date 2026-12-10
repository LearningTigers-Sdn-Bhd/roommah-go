package onboarding

import (
	"strings"

	"golang.org/x/text/currency"
	"golang.org/x/text/language"
)

// CountryDefaults checks a two-letter country code and returns it with that country's usual currency (USD when
// there is none). The owner confirms both in the setup wizard.
func CountryDefaults(country string) (code, currencyCode string, err error) {
	region, parseErr := language.ParseRegion(strings.ToUpper(strings.TrimSpace(country)))
	if parseErr != nil || !region.IsCountry() {
		return "", "", ErrInvalidPropertyCountry
	}
	if region.String() == "MY" {
		return "MY", "MYR", nil
	}
	if unit, ok := currency.FromRegion(region); ok {
		return region.String(), unit.String(), nil
	}
	return region.String(), "USD", nil
}
