package kiosk

import (
	"context"
	"strings"
	"unicode"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/actions/ledger"
	"app/models"
)

type IdentityInput struct {
	Kind        string  `json:"kind"`
	Number      string  `json:"number"`
	FullName    string  `json:"full_name"`
	Nationality string  `json:"nationality"`
	DateOfBirth *string `json:"date_of_birth"`
	Gender      *string `json:"gender"`
	ExpiresOn   *string `json:"expires_on"`
}

type IdentityResult struct {
	Accepted            bool `json:"accepted"`
	NationalityRequired bool `json:"nationality_required"`
}

type GuestCorrectionInput struct {
	FullName    *string `json:"full_name"`
	Nationality *string `json:"nationality"`
}

func ValidateIdentityInput(in IdentityInput) (models.IdentityDocumentType, string, string, bool) {
	var docType models.IdentityDocumentType
	switch strings.TrimSpace(in.Kind) {
	case "my_kad", "mykad":
		docType = models.DocMyKad
	case "passport":
		docType = models.DocPassport
	default:
		return "", "", "", false
	}
	norm := ledger.NormalizeIdentityNumber(in.Number)
	if len(norm) < 4 || len(norm) > 40 {
		return "", "", "", false
	}
	if docType == models.DocMyKad {
		if len(norm) != 12 {
			return "", "", "", false
		}
		for _, r := range norm {
			if !unicode.IsDigit(r) {
				return "", "", "", false
			}
		}
	}
	name := strings.TrimSpace(in.FullName)
	if name == "" || len([]rune(name)) > 150 {
		return "", "", "", false
	}
	return docType, norm, name, true
}

func SaveIdentity(ctx context.Context, prop *models.Property, kiosk *models.Kiosk, stay models.Stay, in IdentityInput) (IdentityResult, error) {
	docType, norm, fullName, ok := ValidateIdentityInput(in)
	if !ok {
		return IdentityResult{Accepted: false}, nil
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (IdentityResult, error) {
		guest, err := StayGuest(ctx, prop.ID, stay)
		if err != nil {
			return IdentityResult{}, err
		}
		if guest == nil {
			return IdentityResult{Accepted: false}, nil
		}

		natCode := normalizeKnownISO(in.Nationality)
		issuing := natCode
		if docType == models.DocMyKad {
			issuing = new("MY")
		}
		expiresOn := parseOptionalDate(in.ExpiresOn)

		doc, err := upsertKioskIdentityDoc(ctx, prop, guest.ID, docType, norm, issuing, expiresOn)
		if err != nil {
			return IdentityResult{}, err
		}
		_, _ = db.Exec(ctx, "update registration_cards set identity_document_id = ?, updated_at = now() where property_id = ? and stay_id = ? and status = 'draft'",
			doc.ID, prop.ID, stay.ID)

		dob := parseOptionalDOB(ctx, in.DateOfBirth)
		gender := parseOptionalGender(in.Gender)
		changed := fillEmptyGuestFields(guest, fullName, natCode, dob, gender)
		if len(changed) > 0 {
			if err := model.Save(ctx, guest); err != nil {
				return IdentityResult{}, err
			}
			if err := core.LogActivity(ctx, new(prop.ID), nil, "guest.updated", "guest", guest.ID, map[string]any{
				"fields": changed, "kiosk_id": kiosk.ID,
			}); err != nil {
				return IdentityResult{}, err
			}
		}
		if err := core.LogActivity(ctx, new(prop.ID), nil, "kiosk.identity_received", "guest", guest.ID, map[string]any{
			"doc_type": docType, "kiosk_id": kiosk.ID,
		}); err != nil {
			return IdentityResult{}, err
		}

		needsNat, err := stayNeedsNationality(ctx, prop.ID, stay, guest)
		if err != nil {
			return IdentityResult{}, err
		}
		return IdentityResult{Accepted: true, NationalityRequired: needsNat}, nil
	})
}

func CorrectGuest(ctx context.Context, prop *models.Property, kiosk *models.Kiosk, stay models.Stay, in GuestCorrectionInput) (bool, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (bool, error) {
		guest, err := StayGuest(ctx, prop.ID, stay)
		if err != nil {
			return false, err
		}
		if guest == nil {
			return false, nil
		}
		var changed []string
		if in.FullName != nil {
			if name := strings.TrimSpace(*in.FullName); name != "" && len([]rune(name)) <= 150 && name != guest.Name {
				guest.Name = name
				key := ledger.NormalizeNameKey(name)
				guest.NameKey = &key
				changed = append(changed, "name")
			}
		}
		if in.Nationality != nil {
			if code := normalizeKnownISO(*in.Nationality); code != nil && (guest.NationalityCode == nil || *guest.NationalityCode != *code) {
				guest.NationalityCode = code
				changed = append(changed, "nationality_code")
			}
		}
		if len(changed) > 0 {
			if err := model.Save(ctx, guest); err != nil {
				return false, err
			}
			if err := core.LogActivity(ctx, new(prop.ID), nil, "guest.updated", "guest", guest.ID, map[string]any{
				"fields": changed, "kiosk_id": kiosk.ID,
			}); err != nil {
				return false, err
			}
		}
		return true, nil
	})
}

func upsertKioskIdentityDoc(ctx context.Context, prop *models.Property, guestID int64, docType models.IdentityDocumentType, norm string, issuing *string, expiresOn *date.Date) (models.GuestIdentityDocument, error) {
	blind := ledger.ComputeIdentityBlindIndex(ctx, norm)
	existing, err := model.Query[models.GuestIdentityDocument]().
		WhereEq("property_id", prop.ID).WhereEq("guest_id", guestID).
		WhereEq("doc_type", docType).WhereEq("number_blind_index", blind).First(ctx)
	if err == nil {
		if issuing != nil {
			existing.IssuingCountryCode = issuing
		}
		if expiresOn != nil {
			existing.ExpiresOn = expiresOn
		}
		if err := model.Save(ctx, &existing); err != nil {
			return models.GuestIdentityDocument{}, err
		}
		return existing, nil
	}
	if !db.IsNotFound(err) {
		return models.GuestIdentityDocument{}, err
	}
	return ledger.AddIdentityDocument(ctx, prop, nil, guestID, ledger.IdentityDocumentInput{
		DocType: docType, Number: norm, IssuingCountryCode: issuing, ExpiresOn: expiresOn,
	})
}

func fillEmptyGuestFields(guest *models.Guest, fullName string, natCode *string, dob *date.Date, gender *models.Gender) []string {
	var changed []string
	if strings.TrimSpace(guest.Name) == "" && fullName != "" {
		guest.Name = fullName
		key := ledger.NormalizeNameKey(fullName)
		guest.NameKey = &key
		changed = append(changed, "name")
	}
	if (guest.NationalityCode == nil || strings.TrimSpace(*guest.NationalityCode) == "") && natCode != nil {
		guest.NationalityCode = natCode
		changed = append(changed, "nationality_code")
	}
	if guest.DateOfBirth == nil && dob != nil {
		guest.DateOfBirth = dob
		changed = append(changed, "date_of_birth")
	}
	if guest.Gender == nil && gender != nil {
		guest.Gender = gender
		changed = append(changed, "gender")
	}
	return changed
}

func normalizeKnownISO(raw string) *string {
	code, ok := core.FindCountryCode(raw)
	if !ok {
		return nil
	}
	return &code
}

func parseOptionalDate(raw *string) *date.Date {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil
	}
	d, err := date.Parse(strings.TrimSpace(*raw))
	if err != nil {
		return nil
	}
	return &d
}

func parseOptionalDOB(ctx context.Context, raw *string) *date.Date {
	d := parseOptionalDate(raw)
	if d == nil {
		return nil
	}
	minDOB := date.Date{Year: 1900, Month: 1, Day: 1}
	today := date.Of(date.Now(ctx))
	if d.Before(minDOB) || d.After(today) {
		return nil
	}
	return d
}

func parseOptionalGender(raw *string) *models.Gender {
	if raw == nil {
		return nil
	}
	g := models.Gender(strings.ToLower(strings.TrimSpace(*raw)))
	if !models.IsValidGender(g) {
		return nil
	}
	return &g
}
