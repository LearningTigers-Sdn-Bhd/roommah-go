package ledger

import (
	"context"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type ResolvedTerms struct {
	Document models.TermsDocument              `json:"document"`
	Locale   models.Locale                     `json:"locale"`
	Locales  []models.Locale                   `json:"locales"`
	Terms    models.RegistrationCardTerms      `json:"terms"`
	Items    []models.RegistrationCardTermItem `json:"items"`
}

func ResolveRegistrationTerms(
	ctx context.Context,
	prop *models.Property,
	unitType *models.UnitType,
	guest *models.Guest,
	requested *models.Locale,
) (*ResolvedTerms, error) {
	candidates, err := candidateTermsDocuments(ctx, prop.ID, unitType)
	if err != nil {
		return nil, err
	}
	defaultLocale := propertyDefaultLocale(ctx, prop.ID)

	for _, doc := range candidates {
		available, err := publishedLocalesForDocument(ctx, doc.ID)
		if err != nil {
			return nil, err
		}
		if len(available) == 0 {
			continue
		}
		var guestLoc *models.Locale
		if guest != nil {
			guestLoc = guest.PreferredLocale
		}
		chosen := pickStartingLocale(available, requested, guestLoc, &defaultLocale)
		terms, err := model.Query[models.RegistrationCardTerms]().
			WhereEq("terms_document_id", doc.ID).WhereEq("locale", string(chosen)).
			OrderByDesc("version").First(ctx)
		if err != nil {
			return nil, err
		}
		items, err := model.Query[models.RegistrationCardTermItem]().
			WhereEq("terms_id", terms.ID).OrderBy("position").OrderBy("id").Get(ctx)
		if err != nil {
			return nil, err
		}
		return &ResolvedTerms{Document: doc, Locale: chosen, Locales: available, Terms: terms, Items: items}, nil
	}
	return nil, nil
}

func ResolveRegistrationTermsForStay(ctx context.Context, prop *models.Property, stay models.Stay, requested *models.Locale) (*ResolvedTerms, error) {
	unitType := stay.UnitType
	if unitType == nil && stay.UnitTypeID > 0 {
		if ut, err := model.Query[models.UnitType]().WhereEq("id", stay.UnitTypeID).WhereEq("property_id", prop.ID).First(ctx); err == nil {
			unitType = &ut
		}
	}
	guest := stay.Guest
	if guest == nil && stay.GuestID > 0 {
		if g, err := model.Query[models.Guest]().WhereEq("id", stay.GuestID).WhereEq("property_id", prop.ID).First(ctx); err == nil {
			guest = &g
		}
	}
	return ResolveRegistrationTerms(ctx, prop, unitType, guest, requested)
}

func RenderTermsText(ctx context.Context, prop *models.Property, raw string) string {
	checkIn, checkOut := "15:00", "11:00"
	if setting, err := model.Query[models.PropertySetting]().WhereEq("property_id", prop.ID).First(ctx); err == nil {
		if setting.CheckInTime != "" {
			checkIn = setting.CheckInTime
		}
		if setting.CheckOutTime != "" {
			checkOut = setting.CheckOutTime
		}
	}
	r := strings.NewReplacer(
		"{{property_name}}", prop.Name,
		"{{check_in_time}}", checkIn,
		"{{check_out_time}}", checkOut,
	)
	return r.Replace(raw)
}

func RegistrationCardLabels(locale models.Locale) map[string]string {
	if locale == models.LocaleMalay {
		return map[string]string{
			"title":           "Kad pendaftaran",
			"language":        "Bahasa",
			"signerName":      "Nama penuh (pengesahan tandatangan)",
			"signature":       "Tandatangan",
			"clear":           "Padam",
			"backToDetails":   "Kembali ke butiran",
			"signButton":      "Tandatangan kad pendaftaran",
			"signedBanner":    "Pra-daftar masuk selesai. Kad pendaftaran anda telah ditandatangani.",
			"guest":           "Tetamu",
			"identity":        "Pengenalan",
			"signedBy":        "Ditandatangani oleh",
			"signedAt":        "Ditandatangani pada",
			"accepted":        "Diterima",
			"guestAndStay":    "Tetamu dan penginapan",
			"acceptance":      "Pengesahan",
			"reservation":     "Tempahan",
			"unit":            "Unit",
			"arrival":         "Ketibaan",
			"departure":       "Berlepas",
			"expectedArrival": "Jangkaan ketibaan",
			"vehiclePlate":    "Nombor kenderaan",
			"remarks":         "Catatan",
			"nationality":     "Warganegara",
		}
	}
	return map[string]string{
		"title":           "Registration card",
		"language":        "Language",
		"signerName":      "Full name (signature confirmation)",
		"signature":       "Signature",
		"clear":           "Clear",
		"backToDetails":   "Back to details",
		"signButton":      "Sign registration card",
		"signedBanner":    "Pre-check-in complete. Your registration card is signed.",
		"guest":           "Guest",
		"identity":        "Identity",
		"signedBy":        "Signed by",
		"signedAt":        "Signed at",
		"accepted":        "Accepted",
		"guestAndStay":    "Guest and stay",
		"acceptance":      "Acceptance",
		"reservation":     "Reservation",
		"unit":            "Unit",
		"arrival":         "Arrival",
		"departure":       "Departure",
		"expectedArrival": "Expected arrival",
		"vehiclePlate":    "Vehicle plate",
		"remarks":         "Remarks",
		"nationality":     "Nationality",
	}
}

func candidateTermsDocuments(ctx context.Context, propertyID int64, unitType *models.UnitType) ([]models.TermsDocument, error) {
	var docs []models.TermsDocument
	if unitType != nil && unitType.TermsDocumentID != nil {
		own, err := model.Query[models.TermsDocument]().
			WhereEq("id", *unitType.TermsDocumentID).WhereEq("property_id", propertyID).
			WhereEq("kind", models.TermsKindRegistration).First(ctx)
		if err == nil {
			docs = append(docs, own)
		} else if !db.IsNotFound(err) {
			return nil, err
		}
	}
	def, err := model.Query[models.TermsDocument]().
		WhereEq("property_id", propertyID).WhereEq("kind", models.TermsKindRegistration).
		WhereEq("is_default", true).First(ctx)
	if err == nil {
		if len(docs) == 0 || docs[0].ID != def.ID {
			docs = append(docs, def)
		}
	} else if !db.IsNotFound(err) {
		return nil, err
	}
	return docs, nil
}

func publishedLocalesForDocument(ctx context.Context, documentID int64) ([]models.Locale, error) {
	raw, err := db.Select[string](ctx, "select distinct locale from registration_card_terms where terms_document_id = ?", documentID)
	if err != nil {
		return nil, err
	}
	var out []models.Locale
	for _, loc := range models.AllLocales() {
		if slices.Contains(raw, string(loc)) {
			out = append(out, loc)
		}
	}
	return out, nil
}

func propertyDefaultLocale(ctx context.Context, propertyID int64) models.Locale {
	setting, err := model.Query[models.PropertySetting]().WhereEq("property_id", propertyID).First(ctx)
	if err == nil && setting.DefaultLocale.Valid() {
		return setting.DefaultLocale
	}
	return models.LocaleEnglish
}

func pickStartingLocale(available []models.Locale, prefs ...*models.Locale) models.Locale {
	for _, p := range prefs {
		if p != nil && slices.Contains(available, *p) {
			return *p
		}
	}
	return available[0]
}
