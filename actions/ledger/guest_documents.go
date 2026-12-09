package ledger

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"unicode"

	"go.laravel.com/config"
	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/actions/core"
	"app/models"
)

var (
	ErrIDDocTypeInvalid   = errors.New("invalid identity document type")
	ErrIDDocNumberInvalid = errors.New("identity number must be at least 4 characters (12 digits for MyKad)")
	ErrIDDocScanMissing   = errors.New("identity document scan not found")
	ErrIDDocScanType      = errors.New("identity scan must be JPEG, PNG, WebP, or PDF")
	ErrGuestMerged        = errors.New("a merged guest cannot be edited")
)

type IdentityDocumentInput struct {
	DocType            models.IdentityDocumentType
	Number             string
	IssuingCountryCode *string
	ExpiresOn          *date.Date
	FrontScan          []byte
	FrontScanMime      string
	BackScan           []byte
	BackScanMime       string
}

func NormalizeIdentityNumber(raw string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(raw) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func ComputeIdentityBlindIndex(ctx context.Context, normalized string) string {
	key := config.From(ctx).App.Key
	mac := hmac.New(sha256.New, []byte("roommah-id-blind-index:"+key))
	_, _ = mac.Write([]byte(normalized))
	return hex.EncodeToString(mac.Sum(nil))
}

func AddIdentityDocument(ctx context.Context, prop *models.Property, actor *models.User, guestID int64, input IdentityDocumentInput) (models.GuestIdentityDocument, error) {
	normalized, err := validateIdentityDocumentInput(input)
	if err != nil {
		return models.GuestIdentityDocument{}, err
	}

	guest, err := model.Query[models.Guest]().WhereEq("id", guestID).WhereEq("property_id", prop.ID).First(ctx)
	if err != nil {
		return models.GuestIdentityDocument{}, err
	}
	if guest.IsAnonymized() {
		return models.GuestIdentityDocument{}, ErrGuestAnonymized
	}
	if guest.MergedIntoID != nil {
		return models.GuestIdentityDocument{}, ErrGuestMerged
	}

	encrypted, err := crypt.EncryptString(ctx, normalized)
	if err != nil {
		return models.GuestIdentityDocument{}, err
	}

	country := NormalizeCountryOpt(input.IssuingCountryCode)
	if country == nil {
		country = input.DocType.DefaultIssuingCountry()
	}

	frontPath, frontMime, err := maybeStoreScan(ctx, prop.ID, guest.ID, "front", input.FrontScan, input.FrontScanMime)
	if err != nil {
		return models.GuestIdentityDocument{}, err
	}
	backPath, backMime, err := maybeStoreScan(ctx, prop.ID, guest.ID, "back", input.BackScan, input.BackScanMime)
	if err != nil {
		return models.GuestIdentityDocument{}, err
	}

	doc := models.GuestIdentityDocument{
		PropertyID:         prop.ID,
		GuestID:            guest.ID,
		DocType:            input.DocType,
		NumberEncrypted:    encrypted,
		NumberBlindIndex:   ComputeIdentityBlindIndex(ctx, normalized),
		NumberLast4:        last4Chars(normalized),
		IssuingCountryCode: country,
		ExpiresOn:          input.ExpiresOn,
		FrontScanPath:      frontPath,
		FrontScanMime:      frontMime,
		BackScanPath:       backPath,
		BackScanMime:       backMime,
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (models.GuestIdentityDocument, error) {
		if err := model.Create(ctx, &doc); err != nil {
			return models.GuestIdentityDocument{}, err
		}
		// Never log the document number.
		err := core.LogActivity(ctx, new(prop.ID), actor, "guest.document_added", "guest", guest.ID, map[string]any{
			"document_id": doc.ID, "doc_type": doc.DocType,
		})
		return doc, err
	})
}

func RevealIdentityDocument(ctx context.Context, prop *models.Property, actor *models.User, guestID, docID int64) (string, error) {
	doc, err := model.Query[models.GuestIdentityDocument]().
		WhereEq("id", docID).WhereEq("property_id", prop.ID).WhereEq("guest_id", guestID).First(ctx)
	if err != nil {
		return "", err
	}

	plain, err := crypt.DecryptString(ctx, doc.NumberEncrypted)
	if err != nil {
		return "", err
	}

	// Audit log access without ever recording the document number.
	if err := core.LogActivity(ctx, new(prop.ID), actor, "guest.document_number_viewed", "guest", guestID, map[string]any{
		"document_id": doc.ID, "doc_type": doc.DocType,
	}); err != nil {
		return "", err
	}

	return doc.DocType.FormatNumber(plain), nil
}

func ReadIdentityDocumentScan(ctx context.Context, prop *models.Property, actor *models.User, guestID, docID int64, side string) ([]byte, string, error) {
	doc, err := model.Query[models.GuestIdentityDocument]().
		WhereEq("id", docID).WhereEq("property_id", prop.ID).WhereEq("guest_id", guestID).First(ctx)
	if err != nil {
		return nil, "", err
	}

	var pathPtr, mimePtr *string
	switch side {
	case "front":
		pathPtr, mimePtr = doc.FrontScanPath, doc.FrontScanMime
	case "back":
		pathPtr, mimePtr = doc.BackScanPath, doc.BackScanMime
	default:
		return nil, "", ErrIDDocScanMissing
	}
	if pathPtr == nil || *pathPtr == "" {
		return nil, "", ErrIDDocScanMissing
	}

	data, err := storage.Get(ctx, *pathPtr)
	if err != nil {
		return nil, "", err
	}

	mime := "application/octet-stream"
	if mimePtr != nil && *mimePtr != "" {
		mime = *mimePtr
	}

	if err := core.LogActivity(ctx, new(prop.ID), actor, "guest.document_scan_viewed", "guest", guestID, map[string]any{
		"document_id": doc.ID, "side": side,
	}); err != nil {
		return nil, "", err
	}

	return data, mime, nil
}

func DeleteIdentityDocument(ctx context.Context, prop *models.Property, actor *models.User, guestID, docID int64) error {
	doc, err := model.Query[models.GuestIdentityDocument]().
		WhereEq("id", docID).WhereEq("property_id", prop.ID).WhereEq("guest_id", guestID).First(ctx)
	if err != nil {
		return err
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, "delete from guest_identity_documents where id = ? and property_id = ?", doc.ID, prop.ID); err != nil {
			return err
		}
		return core.LogActivity(ctx, new(prop.ID), actor, "guest.document_removed", "guest", guestID, map[string]any{"document_id": doc.ID})
	})
	if err != nil {
		return err
	}

	if doc.HasFrontScan() {
		_ = storage.Delete(ctx, *doc.FrontScanPath)
	}
	if doc.HasBackScan() {
		_ = storage.Delete(ctx, *doc.BackScanPath)
	}
	return nil
}

func validateIdentityDocumentInput(input IdentityDocumentInput) (string, error) {
	if !models.IsValidIdentityDocumentType(input.DocType) {
		return "", ErrIDDocTypeInvalid
	}
	normalized := NormalizeIdentityNumber(input.Number)
	if !isValidNormalizedIDNumber(input.DocType, normalized) {
		return "", ErrIDDocNumberInvalid
	}
	if len(input.FrontScan) > 0 && !isAllowedScanMime(input.FrontScanMime) {
		return "", ErrIDDocScanType
	}
	if len(input.BackScan) > 0 && !isAllowedScanMime(input.BackScanMime) {
		return "", ErrIDDocScanType
	}
	return normalized, nil
}

func isValidNormalizedIDNumber(docType models.IdentityDocumentType, normalized string) bool {
	if docType == models.DocMyKad {
		if len(normalized) != 12 {
			return false
		}
		for _, r := range normalized {
			if !unicode.IsDigit(r) {
				return false
			}
		}
		return true
	}
	return len(normalized) >= 4
}

func isAllowedScanMime(mime string) bool {
	switch strings.ToLower(strings.TrimSpace(mime)) {
	case "image/jpeg", "image/png", "image/webp", "application/pdf":
		return true
	default:
		return false
	}
}

func maybeStoreScan(ctx context.Context, propertyID, guestID int64, side string, data []byte, mime string) (*string, *string, error) {
	if len(data) == 0 {
		return nil, nil, nil
	}
	p, err := storePrivateScan(ctx, propertyID, guestID, side, data)
	if err != nil {
		return nil, nil, err
	}
	m := mime
	return &p, &m, nil
}

func storePrivateScan(ctx context.Context, propertyID, guestID int64, side string, data []byte) (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	path := fmt.Sprintf("private/id-docs/%d/%d/%s-%s.bin", propertyID, guestID, side, hex.EncodeToString(buf))
	if err := storage.Put(ctx, path, data); err != nil {
		return "", err
	}
	return path, nil
}

func last4Chars(s string) string {
	if len(s) <= 4 {
		return s
	}
	return s[len(s)-4:]
}
