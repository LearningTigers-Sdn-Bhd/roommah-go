package ledger

import (
	"context"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

func SavePortalGuestIdentity(ctx context.Context, prop *models.Property, actor *models.User, guestID int64, kind models.IdentityDocumentType, number string) error {
	if kind == "" && number == "" {
		return nil
	}
	if !models.IsValidIdentityDocumentType(kind) {
		return ErrIDDocTypeInvalid
	}
	normalized := NormalizeIdentityNumber(number)
	if !isValidNormalizedIDNumber(kind, normalized) {
		return ErrIDDocNumberInvalid
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		doc, err := model.Query[models.GuestIdentityDocument]().WhereEq("property_id", prop.ID).
			WhereEq("guest_id", guestID).WhereNull("front_scan_path").WhereNull("back_scan_path").OrderBy("id").First(ctx)
		if db.IsNotFound(err) {
			_, err := AddIdentityDocument(ctx, prop, actor, guestID, IdentityDocumentInput{DocType: kind, Number: number})
			return err
		}
		if err != nil {
			return err
		}
		doc.NumberEncrypted, err = crypt.EncryptString(ctx, normalized)
		if err != nil {
			return err
		}
		doc.DocType, doc.IssuingCountryCode = kind, kind.DefaultIssuingCountry()
		doc.NumberLast4, doc.NumberBlindIndex = last4Chars(normalized), ComputeIdentityBlindIndex(ctx, normalized)
		if err := model.Save(ctx, &doc); err != nil {
			return err
		}
		return core.LogActivity(ctx, &prop.ID, actor, "guest.document_updated", "guest", guestID, map[string]any{
			"document_id": doc.ID, "doc_type": doc.DocType,
		})
	})
}
