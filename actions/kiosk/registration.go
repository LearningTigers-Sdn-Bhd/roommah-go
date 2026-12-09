package kiosk

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/db"

	"app/actions/guestapp"
	"app/actions/ledger"
	"app/models"
)

var ErrTermsNotReady = errors.New("The registration terms are not ready. Ask our team for help.")

type RegistrationCardTermsView struct {
	Locale       string `json:"locale"`
	TermsVersion int    `json:"terms_version"`
	TermsText    string `json:"terms_text"`
}

func GetRegistrationCard(ctx context.Context, prop *models.Property, stay models.Stay, requested *models.Locale) (RegistrationCardTermsView, error) {
	resolved, err := ledger.ResolveRegistrationTermsForStay(ctx, prop, stay, requested)
	if err != nil {
		return RegistrationCardTermsView{}, err
	}
	if resolved == nil {
		return RegistrationCardTermsView{}, ErrTermsNotReady
	}
	var b strings.Builder
	b.WriteString(strings.TrimSpace(ledger.RenderTermsText(ctx, prop, resolved.Terms.Body)))
	for _, item := range resolved.Items {
		b.WriteString("\n- [ ] ")
		b.WriteString(item.Label)
	}
	return RegistrationCardTermsView{
		Locale:       string(resolved.Locale),
		TermsVersion: resolved.Terms.Version,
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

func SignRegistrationCard(ctx context.Context, prop *models.Property, stay models.Stay, requested *models.Locale, termsVersion int, pngBytes []byte) (bool, error) {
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
	resolved, err := ledger.ResolveRegistrationTermsForStay(ctx, prop, stay, requested)
	if err != nil {
		return false, err
	}
	if resolved == nil || resolved.Terms.Version != termsVersion {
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

	ticked := make([]int64, len(resolved.Items))
	for i, item := range resolved.Items {
		ticked[i] = item.ID
	}
	loc := resolved.Locale
	_, err = guestapp.SignRegistrationCard(ctx, prop, stay, guestapp.SignRegistrationCardInput{
		Locale:        &loc,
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

func hasActiveRegistrationTermsForStay(ctx context.Context, prop *models.Property, stay models.Stay) (bool, error) {
	resolved, err := ledger.ResolveRegistrationTermsForStay(ctx, prop, stay, nil)
	return resolved != nil, err
}

func hasSignedRegistrationCard(ctx context.Context, propertyID, stayID int64) (bool, error) {
	return db.SelectOne[bool](ctx, "select exists(select 1 from registration_cards where property_id = ? and stay_id = ? and status = 'signed')", propertyID, stayID)
}
