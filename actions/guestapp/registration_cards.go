package guestapp

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/actions/core"
	"app/actions/ledger"
	"app/events"
	"app/models"
)

var (
	ErrCardAlreadySigned   = errors.New("this registration card is already signed and cannot be changed")
	ErrCardAlreadyVoid     = errors.New("this registration card is already void")
	ErrChecklistIncomplete = errors.New("please tick every house rule checkbox before signing")
	ErrSignerNameRequired  = errors.New("please enter your full name to sign the registration card")
	ErrSignatureInvalid    = errors.New("signature must be a valid PNG image under 512 KB")
)

type PreCheckInInput struct {
	Name                string
	Email               *string
	Phone               *string
	NationalityCode     *string
	DateOfBirth         *date.Date
	AddressLine1        *string
	City                *string
	CountryCode         *string
	VehiclePlate        *string
	ExpectedArrivalTime *string
	Remarks             *string
}

type SignRegistrationCardInput struct {
	Locale           *models.Locale
	SignerName       string
	TickedItemIDs    []int64
	MarketingConsent bool
	SignaturePNG     []byte
}

func PrepareRegistrationCard(ctx context.Context, prop *models.Property, stay models.Stay) (models.RegistrationCard, error) {
	existing, err := model.Query[models.RegistrationCard]().
		WhereEq("property_id", prop.ID).WhereEq("stay_id", stay.ID).WhereEq("guest_id", stay.GuestID).
		Where("status", "<>", models.RegistrationVoid).First(ctx)
	if err == nil {
		return existing, nil
	}
	if !db.IsNotFound(err) {
		return models.RegistrationCard{}, err
	}

	resolved, err := resolveOrSeedTermsForStay(ctx, prop, stay, nil)
	if err != nil {
		return models.RegistrationCard{}, err
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (models.RegistrationCard, error) {
		seq, err := core.NextPropertySequence(ctx, "registration_cards", prop.ID)
		if err != nil {
			return models.RegistrationCard{}, err
		}
		var termsID *int64
		if resolved != nil {
			termsID = new(resolved.Terms.ID)
		}
		card := models.RegistrationCard{
			PropertyID: prop.ID, StayID: stay.ID, GuestID: stay.GuestID,
			Number: fmt.Sprintf("REG-%s-%05d", prop.Code, seq),
			Status: models.RegistrationDraft, TermsID: termsID,
		}
		if err := model.Create(ctx, &card); err != nil {
			return models.RegistrationCard{}, err
		}
		return card, nil
	})
}

func CardTermsChanged(ctx context.Context, prop *models.Property, stay models.Stay, card models.RegistrationCard) (bool, error) {
	if card.Status != models.RegistrationSigned || card.TermsID == nil {
		return false, nil
	}
	signedTerms, err := model.Query[models.RegistrationCardTerms]().WhereEq("id", *card.TermsID).WhereEq("property_id", prop.ID).First(ctx)
	if err != nil {
		return false, err
	}
	current, err := ledger.ResolveRegistrationTermsForStay(ctx, prop, stay, nil)
	if err != nil || current == nil {
		return false, err
	}
	return signedTerms.TermsDocumentID != current.Document.ID, nil
}

func UpdateGuestPreCheckIn(ctx context.Context, prop *models.Property, stay models.Stay, input PreCheckInInput) (models.RegistrationCard, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.RegistrationCard, error) {
		card, err := PrepareRegistrationCard(ctx, prop, stay)
		if err != nil {
			return models.RegistrationCard{}, err
		}
		if card.Status != models.RegistrationDraft {
			return models.RegistrationCard{}, ErrCardAlreadySigned
		}

		guest, err := model.Query[models.Guest]().WhereEq("id", stay.GuestID).WhereEq("property_id", prop.ID).First(ctx)
		if err != nil {
			return models.RegistrationCard{}, err
		}
		if name := strings.TrimSpace(input.Name); name != "" {
			guest.Name = name
			key := ledger.NormalizeNameKey(name)
			guest.NameKey = &key
		}
		if email := core.TrimOptional(input.Email); email != nil {
			lower := strings.ToLower(*email)
			guest.Email = &lower
		}
		guest.Phone = core.TrimOptional(input.Phone)
		guest.NationalityCode = ledger.NormalizeCountryOpt(input.NationalityCode)
		guest.DateOfBirth = input.DateOfBirth
		guest.AddressLine1 = core.TrimOptional(input.AddressLine1)
		guest.City = core.TrimOptional(input.City)
		guest.CountryCode = ledger.NormalizeCountryOpt(input.CountryCode)
		if err := model.Save(ctx, &guest); err != nil {
			return models.RegistrationCard{}, err
		}
		if err := core.RecordWebhook(ctx, prop.ID, models.WebhookGuestUpdated, map[string]any{"guest": core.WebhookGuest(guest)}); err != nil {
			return models.RegistrationCard{}, err
		}

		card.VehiclePlate = core.TrimOptional(input.VehiclePlate)
		card.ExpectedArrivalTime = core.TrimOptional(input.ExpectedArrivalTime)
		card.Remarks = core.TrimOptional(input.Remarks)
		if err := model.Save(ctx, &card); err != nil {
			return models.RegistrationCard{}, err
		}

		// Never log guest personal data.
		err = core.LogActivity(ctx, new(prop.ID), nil, "registration_card.pre_check_in_saved", "stay", stay.ID, map[string]any{
			"card_id": card.ID,
		})
		return card, err
	})
}

func UploadGuestPreCheckInDocument(ctx context.Context, prop *models.Property, stay models.Stay, input ledger.IdentityDocumentInput) (models.GuestIdentityDocument, error) {
	card, err := PrepareRegistrationCard(ctx, prop, stay)
	if err != nil {
		return models.GuestIdentityDocument{}, err
	}
	if card.Status != models.RegistrationDraft {
		return models.GuestIdentityDocument{}, ErrCardAlreadySigned
	}

	// Reuse Phase 2 encrypted identity document upload verbatim (validation, encryption, private storage, no number logged).
	doc, err := ledger.AddIdentityDocument(ctx, prop, nil, stay.GuestID, input)
	if err != nil {
		return models.GuestIdentityDocument{}, err
	}
	if _, err := db.Exec(ctx, "update registration_cards set identity_document_id = ?, updated_at = now() where id = ? and property_id = ?",
		doc.ID, card.ID, prop.ID); err != nil {
		return models.GuestIdentityDocument{}, err
	}
	return doc, nil
}

func SignRegistrationCard(ctx context.Context, prop *models.Property, stay models.Stay, input SignRegistrationCardInput) (models.RegistrationCard, error) {
	signerName := strings.TrimSpace(input.SignerName)
	if signerName == "" {
		return models.RegistrationCard{}, ErrSignerNameRequired
	}

	resolved, err := resolveOrSeedTermsForStay(ctx, prop, stay, input.Locale)
	if err != nil {
		return models.RegistrationCard{}, err
	}
	if resolved == nil {
		return models.RegistrationCard{}, ledger.ErrTermsEmpty
	}
	tickedLabels, ok := verifyAllTermsTicked(resolved.Items, input.TickedItemIDs)
	if !ok {
		return models.RegistrationCard{}, ErrChecklistIncomplete
	}

	var sigPath *string
	if len(input.SignaturePNG) > 0 {
		p, err := storePrivateSignature(ctx, prop.ID, stay.ID, input.SignaturePNG)
		if err != nil {
			return models.RegistrationCard{}, err
		}
		sigPath = &p
	}

	signed, err := db.TransactionValue(ctx, func(ctx context.Context) (models.RegistrationCard, error) {
		return saveSignedCardTx(ctx, prop, stay, *resolved, tickedLabels, signerName, input.MarketingConsent, sigPath)
	})
	if err != nil {
		return models.RegistrationCard{}, err
	}

	_ = core.NotifyPreCheckInCompleted(ctx, prop, stay)
	_ = event.Dispatch(ctx, events.StayPasscodeSyncNeeded{PropertyID: prop.ID, StayID: stay.ID})
	return signed, nil
}

func saveSignedCardTx(
	ctx context.Context,
	prop *models.Property,
	stay models.Stay,
	resolved ledger.ResolvedTerms,
	tickedLabels []string,
	signerName string,
	marketingConsent bool,
	sigPath *string,
) (models.RegistrationCard, error) {
	card, err := PrepareRegistrationCard(ctx, prop, stay)
	if err != nil {
		return models.RegistrationCard{}, err
	}
	if card.Status != models.RegistrationDraft {
		return models.RegistrationCard{}, ErrCardAlreadySigned
	}
	snap, err := buildFrozenCardSnapshot(ctx, prop, stay, card, resolved, tickedLabels, signerName)
	if err != nil {
		return models.RegistrationCard{}, err
	}
	now := date.Now(ctx)
	snap.SignedAt = now.Format(time.RFC3339)
	encoded := db.NewJSON(snap)

	card.Status, card.TermsID, card.MarketingConsent = models.RegistrationSigned, new(resolved.Terms.ID), marketingConsent
	card.SignerName, card.SignedAt, card.SignaturePath, card.Snapshot = &signerName, &now, sigPath, &encoded
	if err := model.Save(ctx, &card); err != nil {
		return models.RegistrationCard{}, err
	}
	if _, err := db.Exec(ctx, "update guests set preferred_locale = ?, updated_at = ? where id = ? and property_id = ?",
		string(resolved.Locale), now, stay.GuestID, prop.ID); err != nil {
		return models.RegistrationCard{}, err
	}
	return card, core.LogActivity(ctx, new(prop.ID), nil, "registration_card.signed", "stay", stay.ID, map[string]any{
		"card_id": card.ID, "card_number": card.Number, "terms_locale": string(resolved.Locale), "terms_version": resolved.Terms.Version,
	})
}

func VoidRegistrationCard(ctx context.Context, prop *models.Property, actor *models.User, stayID, cardID int64, reason string) (models.RegistrationCard, error) {
	cleanReason := strings.TrimSpace(reason)
	if cleanReason == "" {
		return models.RegistrationCard{}, ledger.ErrVoidReasonRequired
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (models.RegistrationCard, error) {
		card, err := db.SelectOne[models.RegistrationCard](
			ctx, "select * from registration_cards where id = ? and property_id = ? and stay_id = ? for update",
			cardID, prop.ID, stayID,
		)
		if err != nil {
			return models.RegistrationCard{}, err
		}
		if card.Status == models.RegistrationVoid {
			return models.RegistrationCard{}, ErrCardAlreadyVoid
		}
		now := date.Now(ctx)
		card.Status = models.RegistrationVoid
		card.VoidReason = &cleanReason
		card.VoidedAt = &now
		if actor != nil {
			card.VoidedBy = new(actor.ID)
		}
		if err := model.Save(ctx, &card); err != nil {
			return models.RegistrationCard{}, err
		}
		err = core.LogActivity(ctx, new(prop.ID), actor, "registration_card.voided", "stay", stayID, map[string]any{
			"card_id": card.ID, "card_number": card.Number, "reason": cleanReason,
		})
		return card, err
	})
}

func verifyAllTermsTicked(items []models.RegistrationCardTermItem, tickedIDs []int64) ([]string, bool) {
	ticked := make(map[int64]bool, len(tickedIDs))
	for _, id := range tickedIDs {
		ticked[id] = true
	}
	labels := make([]string, 0, len(items))
	for _, item := range items {
		if !ticked[item.ID] {
			return nil, false
		}
		labels = append(labels, item.Label)
	}
	return labels, true
}

func storePrivateSignature(ctx context.Context, propertyID, stayID int64, pngBytes []byte) (string, error) {
	const maxSigBytes = 512 << 10
	if len(pngBytes) == 0 || len(pngBytes) > maxSigBytes || http.DetectContentType(pngBytes) != "image/png" {
		return "", ErrSignatureInvalid
	}
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	path := fmt.Sprintf("private/signatures/%d/%d/%s.png", propertyID, stayID, hex.EncodeToString(buf))
	if err := storage.Put(ctx, path, pngBytes); err != nil {
		return "", err
	}
	return path, nil
}

func resolveOrSeedTermsForStay(ctx context.Context, prop *models.Property, stay models.Stay, requested *models.Locale) (*ledger.ResolvedTerms, error) {
	resolved, err := ledger.ResolveRegistrationTermsForStay(ctx, prop, stay, requested)
	if err != nil || resolved != nil {
		return resolved, err
	}
	if err := ledger.SeedDefaultRegistrationTerms(ctx, prop); err != nil {
		return nil, err
	}
	return ledger.ResolveRegistrationTermsForStay(ctx, prop, stay, requested)
}

func buildFrozenCardSnapshot(
	ctx context.Context,
	prop *models.Property,
	stay models.Stay,
	card models.RegistrationCard,
	resolved ledger.ResolvedTerms,
	tickedLabels []string,
	signerName string,
) (models.RegistrationCardSnapshot, error) {
	guest, err := model.Query[models.Guest]().WhereEq("id", stay.GuestID).WhereEq("property_id", prop.ID).First(ctx)
	if err != nil {
		return models.RegistrationCardSnapshot{}, err
	}
	unitName, unitTypeName := "", ""
	if stay.Unit != nil {
		unitName = stay.Unit.Name
	} else if stay.UnitID != nil {
		if u, err := model.Find[models.Unit](ctx, *stay.UnitID); err == nil {
			unitName = u.Name
		}
	}
	if stay.UnitType != nil {
		unitTypeName = stay.UnitType.Name
	} else if ut, err := model.Find[models.UnitType](ctx, stay.UnitTypeID); err == nil {
		unitTypeName = ut.Name
	}

	maskedID, docType := "", ""
	if card.IdentityDocumentID != nil {
		if doc, err := model.Query[models.GuestIdentityDocument]().WhereEq("id", *card.IdentityDocumentID).WhereEq("property_id", prop.ID).First(ctx); err == nil {
			maskedID = doc.MaskedNumber()
			docType = doc.DocType.Label()
		}
	}

	return models.RegistrationCardSnapshot{
		PropertyName:        prop.Name,
		CardNumber:          card.Number,
		StayReference:       stay.Reference,
		UnitName:            unitName,
		UnitTypeName:        unitTypeName,
		ArrivalDate:         stay.ArrivalDate.String(),
		DepartureDate:       stay.DepartureDate.String(),
		GuestName:           guest.Name,
		GuestEmail:          core.DerefString(guest.Email),
		GuestPhone:          core.DerefString(guest.Phone),
		NationalityCode:     core.DerefString(guest.NationalityCode),
		MaskedID:            maskedID,
		IDDocType:           docType,
		VehiclePlate:        core.DerefString(card.VehiclePlate),
		ExpectedArrivalTime: core.DerefString(card.ExpectedArrivalTime),
		Remarks:             core.DerefString(card.Remarks),
		TermsDocumentName:   resolved.Document.Name,
		TermsLocale:         string(resolved.Locale),
		TermsVersion:        resolved.Terms.Version,
		TermsTitle:          resolved.Terms.Title,
		TermsBody:           ledger.RenderTermsText(ctx, prop, resolved.Terms.Body),
		TickedItems:         tickedLabels,
		SignerName:          signerName,
	}, nil
}
