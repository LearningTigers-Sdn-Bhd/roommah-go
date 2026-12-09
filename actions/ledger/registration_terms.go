package ledger

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

var (
	ErrTermsEmpty               = errors.New("terms title, body, and at least one checklist item are required")
	ErrTermsLocaleInvalid       = errors.New("choose a supported language")
	ErrTermsDocumentNameEmpty   = errors.New("enter a name for this terms document")
	ErrTermsDocumentKindInvalid = errors.New("choose a valid terms document kind")
	ErrTermsDocumentDeleteDeny  = errors.New("the default document or a document linked to a unit type cannot be deleted")
)

type ActiveTermsView struct {
	Document models.TermsDocument              `json:"document"`
	Terms    models.RegistrationCardTerms      `json:"terms"`
	Items    []models.RegistrationCardTermItem `json:"items"`
}

type defaultTermsSeed struct {
	locale models.Locale
	title  string
	body   string
	items  []string
}

var defaultTermsSeeds = []defaultTermsSeed{
	{
		locale: models.LocaleEnglish,
		title:  "House rules and stay terms",
		body:   "Please respect quiet hours after 10:00 PM at {{property_name}}, keep the unit smoke-free, and report any damage promptly.",
		items: []string{
			"I confirm my guest and identity details are accurate.",
			"I agree to follow the house rules and quiet hours.",
			"I accept responsibility for the unit during my stay.",
		},
	},
	{
		locale: models.LocaleMalay,
		title:  "Peraturan rumah dan syarat penginapan",
		body:   "Sila hormati waktu senyap selepas 10:00 malam di {{property_name}}, pastikan unit bebas asap rokok, dan laporkan sebarang kerosakan dengan segera.",
		items: []string{
			"Saya mengesahkan butiran tetamu dan pengenalan diri saya adalah tepat.",
			"Saya bersetuju mematuhi peraturan rumah dan waktu senyap.",
			"Saya menerima tanggungjawab terhadap unit sepanjang penginapan saya.",
		},
	},
}

func SeedDefaultRegistrationTerms(ctx context.Context, prop *models.Property) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		doc, err := ensureDefaultTermsDocumentTx(ctx, prop.ID)
		if err != nil {
			return err
		}
		for _, preset := range defaultTermsSeeds {
			exists, err := db.SelectOne[bool](ctx,
				"select exists(select 1 from registration_card_terms where terms_document_id = ? and locale = ?)",
				doc.ID, string(preset.locale))
			if err != nil {
				return err
			}
			if exists {
				continue
			}
			if err := insertTermsVersionTx(ctx, prop.ID, doc.ID, preset.locale, 1, preset.title, preset.body, preset.items, nil); err != nil {
				return err
			}
		}
		return nil
	})
}

func ListTermsDocuments(ctx context.Context, propertyID int64, kind models.TermsDocumentKind) ([]models.TermsDocument, error) {
	return model.Query[models.TermsDocument]().
		WhereEq("property_id", propertyID).WhereEq("kind", kind).
		OrderByDesc("is_default").OrderBy("name").OrderBy("id").Get(ctx)
}

func CreateTermsDocument(ctx context.Context, prop *models.Property, actor *models.User, kind models.TermsDocumentKind, name string) (models.TermsDocument, error) {
	cleanName := strings.TrimSpace(name)
	if cleanName == "" {
		return models.TermsDocument{}, ErrTermsDocumentNameEmpty
	}
	if !kind.Valid() {
		return models.TermsDocument{}, ErrTermsDocumentKindInvalid
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (models.TermsDocument, error) {
		doc := models.TermsDocument{PropertyID: prop.ID, Kind: kind, Name: cleanName, IsDefault: false}
		if err := model.Create(ctx, &doc); err != nil {
			return models.TermsDocument{}, err
		}
		for _, preset := range defaultTermsSeeds {
			if err := insertTermsVersionTx(ctx, prop.ID, doc.ID, preset.locale, 1, preset.title, preset.body, preset.items, actor); err != nil {
				return models.TermsDocument{}, err
			}
		}
		err := core.LogActivity(ctx, new(prop.ID), actor, "terms_document.created", "terms_document", doc.ID, map[string]any{
			"kind": string(kind), "name": doc.Name,
		})
		return doc, err
	})
}

func DeleteTermsDocument(ctx context.Context, prop *models.Property, actor *models.User, documentID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		doc, err := db.SelectOne[models.TermsDocument](ctx, "select * from terms_documents where id = ? and property_id = ? for update", documentID, prop.ID)
		if err != nil {
			return err
		}
		if doc.IsDefault {
			return ErrTermsDocumentDeleteDeny
		}
		inUse, err := db.SelectOne[bool](ctx, `
			select exists(select 1 from unit_types where property_id = ? and terms_document_id = ?)
			    or exists(select 1 from registration_cards rc join registration_card_terms t on t.id = rc.terms_id where t.terms_document_id = ?)
		`, prop.ID, doc.ID, doc.ID)
		if err != nil {
			return err
		}
		if inUse {
			return ErrTermsDocumentDeleteDeny
		}
		if err := model.Delete(ctx, &doc); err != nil {
			return err
		}
		return core.LogActivity(ctx, new(prop.ID), actor, "terms_document.deleted", "terms_document", doc.ID, map[string]any{"name": doc.Name})
	})
}

func ActiveRegistrationTerms(ctx context.Context, prop *models.Property) (ActiveTermsView, error) {
	resolved, err := ResolveRegistrationTerms(ctx, prop, nil, nil, nil)
	if err != nil {
		return ActiveTermsView{}, err
	}
	if resolved == nil {
		if err := SeedDefaultRegistrationTerms(ctx, prop); err != nil {
			return ActiveTermsView{}, err
		}
		resolved, err = ResolveRegistrationTerms(ctx, prop, nil, nil, nil)
		if err != nil || resolved == nil {
			return ActiveTermsView{}, err
		}
	}
	return ActiveTermsView{Document: resolved.Document, Terms: resolved.Terms, Items: resolved.Items}, nil
}

func SaveRegistrationTerms(ctx context.Context, prop *models.Property, actor *models.User, title, body string, itemLabels []string) (ActiveTermsView, error) {
	doc, err := ensureDefaultTermsDocumentTx(ctx, prop.ID)
	if err != nil {
		return ActiveTermsView{}, err
	}
	return PublishRegistrationTerms(ctx, prop, actor, doc.ID, models.LocaleEnglish, title, body, itemLabels)
}

func PublishRegistrationTerms(ctx context.Context, prop *models.Property, actor *models.User, documentID int64, locale models.Locale, title, body string, itemLabels []string) (ActiveTermsView, error) {
	if !locale.Valid() {
		return ActiveTermsView{}, ErrTermsLocaleInvalid
	}
	cleanTitle, cleanBody, cleanItems := normalizeTermsInput(title, body, itemLabels)
	if cleanTitle == "" || cleanBody == "" || len(cleanItems) == 0 {
		return ActiveTermsView{}, ErrTermsEmpty
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (ActiveTermsView, error) {
		doc, err := db.SelectOne[models.TermsDocument](ctx, "select * from terms_documents where id = ? and property_id = ? for update", documentID, prop.ID)
		if err != nil {
			return ActiveTermsView{}, err
		}
		maxVer, err := db.SelectOne[int](ctx,
			"select coalesce(max(version), 0)::int from registration_card_terms where terms_document_id = ? and locale = ?",
			doc.ID, string(locale))
		if err != nil {
			return ActiveTermsView{}, err
		}
		if _, err := db.Exec(ctx,
			"update registration_card_terms set is_active = false, updated_at = now() where terms_document_id = ? and locale = ? and is_active = true",
			doc.ID, string(locale)); err != nil {
			return ActiveTermsView{}, err
		}
		if err := insertTermsVersionTx(ctx, prop.ID, doc.ID, locale, maxVer+1, cleanTitle, cleanBody, cleanItems, actor); err != nil {
			return ActiveTermsView{}, err
		}
		latest, err := model.Query[models.RegistrationCardTerms]().
			WhereEq("terms_document_id", doc.ID).WhereEq("locale", string(locale)).OrderByDesc("version").First(ctx)
		if err != nil {
			return ActiveTermsView{}, err
		}
		items, err := model.Query[models.RegistrationCardTermItem]().WhereEq("terms_id", latest.ID).OrderBy("position").OrderBy("id").Get(ctx)
		if err != nil {
			return ActiveTermsView{}, err
		}
		err = core.LogActivity(ctx, new(prop.ID), actor, "registration_terms.updated", "terms_document", doc.ID, map[string]any{
			"locale": string(locale), "version": latest.Version, "item_count": len(items),
		})
		return ActiveTermsView{Document: doc, Terms: latest, Items: items}, err
	})
}

func ensureDefaultTermsDocumentTx(ctx context.Context, propertyID int64) (models.TermsDocument, error) {
	doc, err := model.Query[models.TermsDocument]().
		WhereEq("property_id", propertyID).WhereEq("kind", models.TermsKindRegistration).WhereEq("is_default", true).First(ctx)
	if err == nil {
		return doc, nil
	}
	if !db.IsNotFound(err) {
		return models.TermsDocument{}, err
	}
	doc = models.TermsDocument{PropertyID: propertyID, Kind: models.TermsKindRegistration, Name: "Standard", IsDefault: true}
	return doc, model.Create(ctx, &doc)
}

func insertTermsVersionTx(ctx context.Context, propertyID, docID int64, locale models.Locale, version int, title, body string, itemLabels []string, actor *models.User) error {
	now := date.Now(ctx)
	var by *int64
	if actor != nil {
		by = new(actor.ID)
	}
	terms := models.RegistrationCardTerms{
		PropertyID: propertyID, TermsDocumentID: docID, Locale: string(locale), Version: version,
		Title: title, Body: body, IsActive: true, PublishedAt: &now, PublishedBy: by,
	}
	if err := model.Create(ctx, &terms); err != nil {
		return err
	}
	for i, label := range itemLabels {
		item := models.RegistrationCardTermItem{TermsID: terms.ID, Position: i + 1, Label: label}
		if err := model.Create(ctx, &item); err != nil {
			return err
		}
	}
	return nil
}

func normalizeTermsInput(title, body string, itemLabels []string) (string, string, []string) {
	cleanTitle := strings.TrimSpace(title)
	cleanBody := strings.TrimSpace(strings.ReplaceAll(body, "\r\n", "\n"))
	var cleanItems []string
	for _, raw := range itemLabels {
		if trimmed := strings.TrimSpace(raw); trimmed != "" {
			cleanItems = append(cleanItems, trimmed)
		}
	}
	return cleanTitle, cleanBody, cleanItems
}
