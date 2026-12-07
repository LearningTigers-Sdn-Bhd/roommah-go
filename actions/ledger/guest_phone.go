package ledger

import (
	"strings"

	"app/actions/core"
)

func guestPhoneKeys(country string, raw *string) []string {
	original := strings.TrimSpace(core.DerefString(raw))
	digits := strings.Map(func(char rune) rune {
		if char >= '0' && char <= '9' {
			return char
		}
		return -1
	}, original)
	if len(digits) < 7 || len(digits) > 17 {
		return []string{}
	}
	dial := map[string]string{"MY": "60", "SG": "65", "TH": "66", "ID": "62", "PH": "63", "VN": "84", "BN": "673", "KH": "855", "LA": "856", "MM": "95"}[country]
	switch {
	case strings.HasPrefix(digits, "00"):
		digits = digits[2:]
	case strings.HasPrefix(original, "+"):
	case dial != "" && strings.HasPrefix(digits, "0"):
		digits = dial + digits[1:]
	case dial == "65" && len(digits) == 8:
		digits = dial + digits
	}
	keys := []string{digits, "00" + digits}
	if dial != "" && strings.HasPrefix(digits, dial) && len(digits) > len(dial) {
		local := strings.TrimPrefix(digits, dial)
		if country != "SG" {
			local = "0" + local
		}
		keys = append(keys, local)
	}
	return keys
}
