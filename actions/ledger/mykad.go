package ledger

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/actions/core"
	"app/models"
)

const MaxMyKadPortraitBytes = 10 << 20

var (
	ErrMyKadPortraitInvalid = errors.New("MyKad portrait must be a valid JPEG, PNG, or WebP image")
	ErrMyKadNameRequired    = errors.New("Enter the guest's name from the MyKad.")
)

type MyKadScanInput struct {
	Name            string
	ICNumber        string
	DateOfBirth     *date.Date
	Gender          *models.Gender
	NationalityCode *string
	AddressLine1    *string
	AddressLine2    *string
	City            *string
	State           *string
	PostalCode      *string
	CountryCode     *string
	Portrait        []byte
	PortraitMime    string
	KeepExisting    bool
}

type MyKadScanResult struct {
	Guest           models.Guest
	Document        models.GuestIdentityDocument
	Matched         bool
	Created         bool
	DocumentCreated bool
}

type MyKadCandidate struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type MyKadMatchConflictError struct {
	Candidates []MyKadCandidate
}

func (e MyKadMatchConflictError) Error() string {
	return "More than one guest matches this MyKad. Pick the guest profile to update or merge duplicates first."
}

func ApplyMyKadScanToGuest(ctx context.Context, prop *models.Property, actor *models.User, guestID int64, input MyKadScanInput) (MyKadScanResult, error) {
	normalizedIC, err := validateMyKadScanInput(input, false)
	if err != nil {
		return MyKadScanResult{}, err
	}
	var storedPath string
	res, err := db.TransactionValue(ctx, func(ctx context.Context) (MyKadScanResult, error) {
		guest, err := model.Query[models.Guest]().WhereEq("id", guestID).WhereEq("property_id", prop.ID).LockForUpdate().First(ctx)
		if err != nil {
			return MyKadScanResult{}, err
		}
		if guest.IsAnonymized() {
			return MyKadScanResult{}, ErrGuestAnonymized
		}
		if guest.MergedIntoID != nil {
			return MyKadScanResult{}, ErrGuestMerged
		}
		if _, err := updateGuestFromMyKadTx(ctx, prop, actor, &guest, input); err != nil {
			return MyKadScanResult{}, err
		}
		doc, createdDoc, scanPath, err := upsertMyKadDocumentTx(ctx, prop, actor, guest.ID, normalizedIC, input.Portrait, input.PortraitMime)
		if err != nil {
			return MyKadScanResult{}, err
		}
		storedPath = scanPath
		return MyKadScanResult{Guest: guest, Document: doc, Matched: true, DocumentCreated: createdDoc}, nil
	})
	if err != nil && storedPath != "" {
		_ = storage.Delete(ctx, storedPath)
	}
	return res, err
}

func IngestDeskMyKadScan(ctx context.Context, prop *models.Property, actor *models.User, input MyKadScanInput) (MyKadScanResult, error) {
	normalizedIC, err := validateMyKadScanInput(input, true)
	if err != nil {
		return MyKadScanResult{}, err
	}
	blindIdx := ComputeIdentityBlindIndex(ctx, normalizedIC)
	matches, err := db.Select[MyKadCandidate](ctx, `
		select distinct g.id, g.name
		from guests g
		join guest_identity_documents d on d.guest_id = g.id and d.property_id = g.property_id
		where g.property_id = ? and g.anonymized_at is null and g.merged_into_id is null
		  and d.doc_type = 'mykad' and d.number_blind_index = ?
		order by g.id asc
	`, prop.ID, blindIdx)
	if err != nil {
		return MyKadScanResult{}, err
	}
	if len(matches) > 1 {
		return MyKadScanResult{}, MyKadMatchConflictError{Candidates: matches}
	}
	if len(matches) == 1 {
		input.KeepExisting = true
		return ApplyMyKadScanToGuest(ctx, prop, actor, matches[0].ID, input)
	}
	return createGuestFromMyKad(ctx, prop, actor, normalizedIC, input)
}

func createGuestFromMyKad(ctx context.Context, prop *models.Property, actor *models.User, normalizedIC string, input MyKadScanInput) (MyKadScanResult, error) {
	var storedPath string
	res, err := db.TransactionValue(ctx, func(ctx context.Context) (MyKadScanResult, error) {
		name := strings.TrimSpace(input.Name)
		key := NormalizeNameKey(name)
		guest := models.Guest{
			PropertyID:      prop.ID,
			Name:            name,
			NameKey:         &key,
			NationalityCode: mykadCountryOrDefault(input.NationalityCode),
			DateOfBirth:     input.DateOfBirth,
			Gender:          input.Gender,
			AddressLine1:    joinMyKadAddress(input.AddressLine1, input.AddressLine2),
			City:            core.TrimOptional(input.City),
			CountryCode:     mykadCountryOrDefault(input.CountryCode),
			BillingState:    core.TrimOptional(input.State),
			BillingPostcode: core.TrimOptional(input.PostalCode),
		}
		if err := model.Create(ctx, &guest); err != nil {
			return MyKadScanResult{}, err
		}
		if err := core.RecordWebhook(ctx, prop.ID, models.WebhookGuestCreated, map[string]any{"guest": core.WebhookGuest(guest)}); err != nil {
			return MyKadScanResult{}, err
		}
		if err := core.LogActivity(ctx, new(prop.ID), actor, "guest.created", "guest", guest.ID, map[string]any{"source": "mykad_reader"}); err != nil {
			return MyKadScanResult{}, err
		}
		doc, createdDoc, scanPath, err := upsertMyKadDocumentTx(ctx, prop, actor, guest.ID, normalizedIC, input.Portrait, input.PortraitMime)
		if err != nil {
			return MyKadScanResult{}, err
		}
		storedPath = scanPath
		return MyKadScanResult{Guest: guest, Document: doc, Created: true, DocumentCreated: createdDoc}, nil
	})
	if err != nil && storedPath != "" {
		_ = storage.Delete(ctx, storedPath)
	}
	return res, err
}

func updateGuestFromMyKadTx(ctx context.Context, prop *models.Property, actor *models.User, guest *models.Guest, input MyKadScanInput) ([]string, error) {
	changed := applyMyKadFieldsToGuest(guest, input)
	if len(changed) == 0 {
		return nil, nil
	}
	key := NormalizeNameKey(guest.Name)
	guest.NameKey = &key
	if err := model.Save(ctx, guest); err != nil {
		return nil, err
	}
	if err := core.RecordWebhook(ctx, prop.ID, models.WebhookGuestUpdated, map[string]any{"guest": core.WebhookGuest(*guest)}); err != nil {
		return nil, err
	}
	// Never log guest PII or IC numbers; only field names that changed.
	err := core.LogActivity(ctx, new(prop.ID), actor, "guest.updated", "guest", guest.ID, map[string]any{
		"source": "mykad_reader", "changed": changed,
	})
	return changed, err
}

func upsertMyKadDocumentTx(
	ctx context.Context,
	prop *models.Property,
	actor *models.User,
	guestID int64,
	normalizedIC string,
	portrait []byte,
	portraitMime string,
) (models.GuestIdentityDocument, bool, string, error) {
	blindIdx := ComputeIdentityBlindIndex(ctx, normalizedIC)
	existing, err := model.Query[models.GuestIdentityDocument]().
		WhereEq("property_id", prop.ID).WhereEq("guest_id", guestID).
		WhereEq("doc_type", models.DocMyKad).WhereEq("number_blind_index", blindIdx).
		OrderBy("id").First(ctx)
	if err == nil {
		return attachPortraitIfMissingTx(ctx, prop, actor, guestID, existing, portrait, portraitMime)
	}
	if !db.IsNotFound(err) {
		return models.GuestIdentityDocument{}, false, "", err
	}
	encrypted, err := crypt.EncryptString(ctx, normalizedIC)
	if err != nil {
		return models.GuestIdentityDocument{}, false, "", err
	}
	frontPath, frontMime, err := maybeStoreScan(ctx, prop.ID, guestID, "front", portrait, portraitMime)
	if err != nil {
		return models.GuestIdentityDocument{}, false, "", err
	}
	doc := models.GuestIdentityDocument{
		PropertyID:         prop.ID,
		GuestID:            guestID,
		DocType:            models.DocMyKad,
		NumberEncrypted:    encrypted,
		NumberBlindIndex:   blindIdx,
		NumberLast4:        last4Chars(normalizedIC),
		IssuingCountryCode: models.DocMyKad.DefaultIssuingCountry(),
		FrontScanPath:      frontPath,
		FrontScanMime:      frontMime,
	}
	if err := model.Create(ctx, &doc); err != nil {
		return models.GuestIdentityDocument{}, false, core.DerefString(frontPath), err
	}
	err = core.LogActivity(ctx, new(prop.ID), actor, "guest.document_added", "guest", guestID, map[string]any{
		"document_id": doc.ID, "doc_type": doc.DocType, "source": "mykad_reader",
	})
	return doc, true, core.DerefString(frontPath), err
}

func attachPortraitIfMissingTx(
	ctx context.Context,
	prop *models.Property,
	actor *models.User,
	guestID int64,
	existing models.GuestIdentityDocument,
	portrait []byte,
	portraitMime string,
) (models.GuestIdentityDocument, bool, string, error) {
	if len(portrait) == 0 || existing.HasFrontScan() {
		return existing, false, "", nil
	}
	path, mime, err := maybeStoreScan(ctx, prop.ID, guestID, "front", portrait, portraitMime)
	if err != nil {
		return models.GuestIdentityDocument{}, false, "", err
	}
	existing.FrontScanPath, existing.FrontScanMime = path, mime
	if err := model.Save(ctx, &existing); err != nil {
		return models.GuestIdentityDocument{}, false, core.DerefString(path), err
	}
	err = core.LogActivity(ctx, new(prop.ID), actor, "guest.document_updated", "guest", guestID, map[string]any{
		"document_id": existing.ID, "doc_type": existing.DocType, "source": "mykad_reader",
	})
	return existing, false, core.DerefString(path), err
}
