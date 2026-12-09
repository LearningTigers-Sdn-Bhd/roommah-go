package kiosk

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/guestapp"
	"app/models"
)

var ErrTermsNotReady = errors.New("The registration terms are not ready. Ask our team for help.")

type RegistrationCardTermsView struct {
	TermsVersion int    `json:"terms_version"`
	TermsText    string `json:"terms_text"`
}

func GetRegistrationCard(ctx context.Context, prop *models.Property) (RegistrationCardTermsView, error) {
	terms, items, err := loadActiveTerms(ctx, prop.ID)
	if err != nil {
		return RegistrationCardTermsView{}, err
	}
	var b strings.Builder
	b.WriteString(strings.TrimSpace(terms.Body))
	for _, item := range items {
		b.WriteString("\n- [ ] ")
		b.WriteString(item.Label)
	}
	return RegistrationCardTermsView{
		TermsVersion: terms.Version,
		TermsText:    b.String(),
	}, nil
}

func DecodeSignaturePNG(raw string) ([]byte, bool) {
	const maxBytes = 512 << 10
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, false
	}
	if strings.HasPrefix(trimmed, "data:") {
		const prefix = "data:image/png;base64,"
		if !strings.HasPrefix(trimmed, prefix) {
			return nil, false
		}
		trimmed = strings.TrimPrefix(trimmed, prefix)
	}
	pngBytes, err := base64.StdEncoding.DecodeString(trimmed)
	if err != nil || len(pngBytes) == 0 || len(pngBytes) > maxBytes || http.DetectContentType(pngBytes) != "image/png" {
		return nil, false
	}
	return pngBytes, true
}

func SignRegistrationCard(ctx context.Context, prop *models.Property, stay models.Stay, termsVersion int, pngBytes []byte) (bool, error) {
	if len(pngBytes) == 0 {
		return false, nil
	}
	signed, err := hasSignedRegistrationCard(ctx, prop.ID, stay.ID)
	if err != nil {
		return false, err
	}
	if signed {
		return true, nil
	}
	terms, items, err := loadActiveTerms(ctx, prop.ID)
	if errors.Is(err, ErrTermsNotReady) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if terms.Version != termsVersion {
		return false, nil
	}
	guest, err := StayGuest(ctx, prop.ID, stay)
	if err != nil {
		return false, err
	}
	if guest == nil || strings.TrimSpace(guest.Name) == "" {
		return false, nil
	}

	card, err := guestapp.PrepareRegistrationCard(ctx, prop, stay)
	if err != nil {
		return false, err
	}
	if card.Status == models.RegistrationSigned {
		return true, nil
	}
	if card.IdentityDocumentID == nil {
		if docID, dErr := db.SelectOne[int64](ctx, "select id from guest_identity_documents where property_id = ? and guest_id = ? order by id desc limit 1", prop.ID, guest.ID); dErr == nil {
			_, _ = db.Exec(ctx, "update registration_cards set identity_document_id = ?, updated_at = now() where id = ? and property_id = ?", docID, card.ID, prop.ID)
		}
	}

	ticked := make([]int64, len(items))
	for i, item := range items {
		ticked[i] = item.ID
	}
	_, err = guestapp.SignRegistrationCard(ctx, prop, stay, guestapp.SignRegistrationCardInput{
		SignerName:    guest.Name,
		TickedItemIDs: ticked,
		SignaturePNG:  pngBytes,
	})
	if errors.Is(err, guestapp.ErrCardAlreadySigned) {
		return true, nil
	}
	if errors.Is(err, guestapp.ErrSignatureInvalid) || errors.Is(err, guestapp.ErrSignerNameRequired) || errors.Is(err, guestapp.ErrChecklistIncomplete) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func loadActiveTerms(ctx context.Context, propertyID int64) (models.RegistrationCardTerms, []models.RegistrationCardTermItem, error) {
	terms, err := model.Query[models.RegistrationCardTerms]().
		WhereEq("property_id", propertyID).WhereEq("is_active", true).OrderByDesc("version").First(ctx)
	if db.IsNotFound(err) {
		return models.RegistrationCardTerms{}, nil, ErrTermsNotReady
	}
	if err != nil {
		return models.RegistrationCardTerms{}, nil, err
	}
	items, err := model.Query[models.RegistrationCardTermItem]().
		WhereEq("terms_id", terms.ID).OrderBy("position").OrderBy("id").Get(ctx)
	return terms, items, err
}

func hasActiveRegistrationTerms(ctx context.Context, propertyID int64) (bool, error) {
	return db.SelectOne[bool](ctx, "select exists(select 1 from registration_card_terms where property_id = ? and is_active = true)", propertyID)
}

func hasSignedRegistrationCard(ctx context.Context, propertyID, stayID int64) (bool, error) {
	return db.SelectOne[bool](ctx, "select exists(select 1 from registration_cards where property_id = ? and stay_id = ? and status = 'signed')", propertyID, stayID)
}
