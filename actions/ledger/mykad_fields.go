package ledger

import (
	"encoding/base64"
	"net/http"
	"strings"

	"app/actions/core"
	"app/models"
)

func DecodeMyKadPortrait(raw string) ([]byte, string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, "", nil
	}
	if idx := strings.Index(trimmed, ","); strings.HasPrefix(strings.ToLower(trimmed), "data:") && idx >= 0 {
		trimmed = strings.TrimSpace(trimmed[idx+1:])
	}
	maxEncoded := base64.StdEncoding.EncodedLen(MaxMyKadPortraitBytes) + 64
	if len(trimmed) > maxEncoded {
		return nil, "", ErrMyKadPortraitInvalid
	}
	data, err := base64.StdEncoding.DecodeString(trimmed)
	if err != nil {
		data, err = base64.RawStdEncoding.DecodeString(trimmed)
	}
	if err != nil || len(data) == 0 || len(data) > MaxMyKadPortraitBytes {
		return nil, "", ErrMyKadPortraitInvalid
	}
	mime := http.DetectContentType(data)
	if !isAllowedPortraitMime(mime) {
		return nil, "", ErrMyKadPortraitInvalid
	}
	return data, mime, nil
}

func applyMyKadFieldsToGuest(guest *models.Guest, input MyKadScanInput) []string {
	var changed []string
	if name := strings.TrimSpace(input.Name); name != "" && (!input.KeepExisting || strings.TrimSpace(guest.Name) == "") && guest.Name != name {
		guest.Name = name
		changed = append(changed, "name")
	}
	applyOptField(&changed, "nationality_code", &guest.NationalityCode, mykadCountryOrDefault(input.NationalityCode), input.KeepExisting)
	applyOptField(&changed, "date_of_birth", &guest.DateOfBirth, input.DateOfBirth, input.KeepExisting)
	applyOptField(&changed, "gender", &guest.Gender, input.Gender, input.KeepExisting)
	applyOptField(&changed, "address_line1", &guest.AddressLine1, joinMyKadAddress(input.AddressLine1, input.AddressLine2), input.KeepExisting)
	applyOptField(&changed, "city", &guest.City, core.TrimOptional(input.City), input.KeepExisting)
	applyOptField(&changed, "country_code", &guest.CountryCode, mykadCountryOrDefault(input.CountryCode), input.KeepExisting)
	applyOptField(&changed, "billing_state", &guest.BillingState, core.TrimOptional(input.State), input.KeepExisting)
	applyOptField(&changed, "billing_postcode", &guest.BillingPostcode, core.TrimOptional(input.PostalCode), input.KeepExisting)
	return changed
}

func validateMyKadScanInput(input MyKadScanInput, requireName bool) (string, error) {
	if requireName && strings.TrimSpace(input.Name) == "" {
		return "", ErrMyKadNameRequired
	}
	if err := validateGuestGender(input.Gender); err != nil {
		return "", err
	}
	normalized := NormalizeIdentityNumber(input.ICNumber)
	if !isValidNormalizedIDNumber(models.DocMyKad, normalized) {
		return "", ErrIDDocNumberInvalid
	}
	if len(input.Portrait) > 0 && !isAllowedPortraitMime(input.PortraitMime) {
		return "", ErrMyKadPortraitInvalid
	}
	return normalized, nil
}

func isAllowedPortraitMime(mime string) bool {
	switch strings.ToLower(strings.TrimSpace(mime)) {
	case "image/jpeg", "image/png", "image/webp":
		return true
	default:
		return false
	}
}

func mykadCountryOrDefault(raw *string) *string {
	if norm := NormalizeCountryOpt(raw); norm != nil {
		return norm
	}
	my := "MY"
	return &my
}

func joinMyKadAddress(line1, line2 *string) *string {
	a, b := core.TrimOptional(line1), core.TrimOptional(line2)
	switch {
	case a != nil && b != nil:
		joined := *a + ", " + *b
		return &joined
	case a != nil:
		return a
	default:
		return b
	}
}

func applyOptField[T comparable](changed *[]string, name string, target **T, incoming *T, keepExisting bool) {
	if incoming == nil {
		return
	}
	var zero T
	if *incoming == zero {
		return
	}
	if keepExisting && *target != nil && **target != zero {
		return
	}
	if *target != nil && **target == *incoming {
		return
	}
	*target = new(*incoming)
	*changed = append(*changed, name)
}
