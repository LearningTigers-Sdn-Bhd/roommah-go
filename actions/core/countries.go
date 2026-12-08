package core

import (
	"errors"
	"strings"

	"app/models"
)

var ErrInvalidPhone = errors.New("Enter a valid phone number.")
var ErrInvalidCountry = errors.New("Choose a valid country.")

var isoCountries = []models.EnumOption{
	{Value: "MY", Label: "Malaysia"},
	{Value: "SG", Label: "Singapore"},
	{Value: "ID", Label: "Indonesia"},
	{Value: "TH", Label: "Thailand"},
	{Value: "BN", Label: "Brunei"},
	{Value: "PH", Label: "Philippines"},
	{Value: "VN", Label: "Vietnam"},
	{Value: "KH", Label: "Cambodia"},
	{Value: "LA", Label: "Laos"},
	{Value: "MM", Label: "Myanmar"},
	{Value: "AU", Label: "Australia"},
	{Value: "CA", Label: "Canada"},
	{Value: "CN", Label: "China"},
	{Value: "DE", Label: "Germany"},
	{Value: "FR", Label: "France"},
	{Value: "GB", Label: "United Kingdom"},
	{Value: "HK", Label: "Hong Kong"},
	{Value: "IN", Label: "India"},
	{Value: "IT", Label: "Italy"},
	{Value: "JP", Label: "Japan"},
	{Value: "KR", Label: "South Korea"},
	{Value: "NL", Label: "Netherlands"},
	{Value: "NZ", Label: "New Zealand"},
	{Value: "SA", Label: "Saudi Arabia"},
	{Value: "TW", Label: "Taiwan"},
	{Value: "AE", Label: "United Arab Emirates"},
	{Value: "US", Label: "United States"},
}

var countryDialCodes = map[string]string{
	"MY": "60", "SG": "65", "ID": "62", "TH": "66", "BN": "673",
	"PH": "63", "VN": "84", "KH": "855", "LA": "856", "MM": "95",
	"AU": "61", "GB": "44", "US": "1", "CN": "86", "JP": "81",
}

func CountryOptions() []models.EnumOption {
	out := make([]models.EnumOption, len(isoCountries))
	copy(out, isoCountries)
	return out
}

func FindCountryCode(raw string) (string, bool) {
	needle := strings.TrimSpace(raw)
	if needle == "" {
		return "", false
	}
	upper := strings.ToUpper(needle)
	lower := strings.ToLower(needle)
	for _, c := range isoCountries {
		if c.Value == upper || strings.ToLower(c.Label) == lower {
			return c.Value, true
		}
	}
	return "", false
}

func CountryName(code string) string {
	upper := strings.ToUpper(strings.TrimSpace(code))
	for _, c := range isoCountries {
		if c.Value == upper {
			return c.Label
		}
	}
	return upper
}

func FormatBillingAddress(line1, line2, postal, city, state, countryCode *string) string {
	l1 := strings.TrimSpace(DerefString(line1))
	l2 := strings.TrimSpace(DerefString(line2))
	pc := strings.TrimSpace(DerefString(postal))
	ct := strings.TrimSpace(DerefString(city))
	st := strings.TrimSpace(DerefString(state))
	cc := strings.TrimSpace(DerefString(countryCode))

	hasLocality := l1 != "" || l2 != "" || pc != "" || ct != ""
	var lines []string
	if l1 != "" {
		lines = append(lines, l1)
	}
	if l2 != "" {
		lines = append(lines, l2)
	}
	if pc != "" && ct != "" {
		lines = append(lines, pc+" "+ct)
	} else if pc != "" {
		lines = append(lines, pc)
	} else if ct != "" {
		lines = append(lines, ct)
	}
	country := ""
	if hasLocality && cc != "" {
		country = CountryName(cc)
	}
	if st != "" && country != "" {
		lines = append(lines, st+", "+country)
	} else if st != "" {
		lines = append(lines, st)
	} else if country != "" {
		lines = append(lines, country)
	}
	return strings.Join(lines, "\n")
}

func NormalizePhone(countryCode string, raw *string) (*string, error) {
	trimmed := strings.TrimSpace(DerefString(raw))
	if trimmed == "" {
		return nil, nil
	}
	var digits strings.Builder
	for _, r := range trimmed {
		switch {
		case r >= '0' && r <= '9':
			digits.WriteRune(r)
		case r == '+' || r == ' ' || r == '-' || r == '(' || r == ')' || r == '.':
		default:
			return nil, ErrInvalidPhone
		}
	}
	d := digits.String()
	if len(d) < 7 || len(d) > 15 {
		return nil, ErrInvalidPhone
	}
	dial := countryDialCodes[strings.ToUpper(strings.TrimSpace(countryCode))]
	switch {
	case strings.HasPrefix(trimmed, "+"):
		return new("+" + d), nil
	case strings.HasPrefix(d, "00"):
		return new("+" + d[2:]), nil
	case dial != "" && strings.HasPrefix(d, "0"):
		return new("+" + dial + d[1:]), nil
	case dial != "" && strings.HasPrefix(d, dial):
		return new("+" + d), nil
	case dial != "":
		return new("+" + dial + d), nil
	default:
		return new("+" + d), nil
	}
}
