package guestapp_test

import (
	"encoding/base64"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/webtest"

	"app/actions/core"
	"app/actions/guestapp"
	"app/actions/inventory"
	"app/actions/kiosk"
	"app/actions/ledger"
	"app/database/factories"
	"app/features"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func tinyPNGBytes() []byte {
	raw, _ := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg==")
	return raw
}

func TestRegistrationTermsResolverPriorityAndFallbacks(t *testing.T) {
	client := tests.New(t)
	_ = mailtest.New(client)
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	ctx := client.Context()
	if err := ledger.SeedDefaultRegistrationTerms(ctx, &prop); err != nil {
		t.Fatal(err)
	}

	// 1. Property default document and default language (en) used without unit type or guest.
	res, err := ledger.ResolveRegistrationTerms(ctx, &prop, nil, nil, nil)
	if err != nil || res == nil {
		t.Fatalf("resolve default terms: %v", err)
	}
	if !res.Document.IsDefault || res.Locale != models.LocaleEnglish || !slices.Equal(res.Locales, []models.Locale{models.LocaleEnglish, models.LocaleMalay}) || res.Terms.Version != 1 {
		t.Fatalf("unexpected default resolution: %+v", res)
	}

	// 2. Guest preferred_locale wins over property default, and requested locale wins over both.
	guest := client.Create(factories.Guest.For("property", prop))
	_, _ = db.Exec(ctx, "update guests set preferred_locale = 'ms' where id = ?", guest.ID)
	guest, _ = model.Find[models.Guest](ctx, guest.ID)
	resGuest, _ := ledger.ResolveRegistrationTerms(ctx, &prop, nil, &guest, nil)
	if resGuest.Locale != models.LocaleMalay {
		t.Fatalf("expected guest preferred ms, got %s", resGuest.Locale)
	}
	en := models.LocaleEnglish
	resReq, _ := ledger.ResolveRegistrationTerms(ctx, &prop, nil, &guest, &en)
	if resReq.Locale != models.LocaleEnglish {
		t.Fatalf("expected explicit en to override guest ms, got %s", resReq.Locale)
	}

	// 3. Latest published version is returned.
	_, err = ledger.PublishRegistrationTerms(ctx, &prop, &owner, res.Document.ID, models.LocaleEnglish, "V2", "Second text", []string{"Check 1"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = ledger.PublishRegistrationTerms(ctx, &prop, &owner, res.Document.ID, models.LocaleEnglish, "V3", "Third text", []string{"Check 1"})
	if err != nil {
		t.Fatal(err)
	}
	resLatest, _ := ledger.ResolveRegistrationTerms(ctx, &prop, nil, nil, nil)
	if resLatest.Terms.Version != 3 || resLatest.Terms.Body != "Third text" {
		t.Fatalf("expected v3 Third text, got v%d %q", resLatest.Terms.Version, resLatest.Terms.Body)
	}
}

func TestRegistrationTermsResolverUnitTypeOverridesAndFallbacks(t *testing.T) {
	client := tests.New(t)
	_ = mailtest.New(client)
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	guest := client.Create(factories.Guest.For("property", prop))
	ctx := client.Context()
	if err := ledger.SeedDefaultRegistrationTerms(ctx, &prop); err != nil {
		t.Fatal(err)
	}

	// Unit type document replaces the default one; missing locale falls back to that document's available locale.
	dormDoc, err := ledger.CreateTermsDocument(ctx, &prop, &owner, models.TermsKindRegistration, "Dorm")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = db.Exec(ctx, "delete from registration_card_terms where terms_document_id = ? and locale = 'ms'", dormDoc.ID)
	ut, err := inventory.CreateUnitType(ctx, &prop, &owner, inventory.UnitTypeInput{
		Name: "Dorm Suite", MaxAdults: 2, BaseOccupancy: 2, TermsDocumentID: new(dormDoc.ID),
	})
	if err != nil {
		t.Fatal(err)
	}
	ms := models.LocaleMalay
	resDorm, _ := ledger.ResolveRegistrationTerms(ctx, &prop, &ut, &guest, &ms)
	if resDorm == nil || resDorm.Document.ID != dormDoc.ID || resDorm.Locale != models.LocaleEnglish || !slices.Equal(resDorm.Locales, []models.Locale{models.LocaleEnglish}) {
		t.Fatalf("expected Dorm doc falling back to en, got %+v", resDorm)
	}

	// Empty unit type document falls back to property default.
	emptyDoc, _ := ledger.CreateTermsDocument(ctx, &prop, &owner, models.TermsKindRegistration, "Empty")
	_, _ = db.Exec(ctx, "delete from registration_card_terms where terms_document_id = ?", emptyDoc.ID)
	utEmpty, _ := inventory.CreateUnitType(ctx, &prop, &owner, inventory.UnitTypeInput{
		Name: "Empty Terms Unit", MaxAdults: 2, BaseOccupancy: 2, TermsDocumentID: new(emptyDoc.ID),
	})
	resEmpty, _ := ledger.ResolveRegistrationTerms(ctx, &prop, &utEmpty, nil, nil)
	if resEmpty == nil || !resEmpty.Document.IsDefault {
		t.Fatalf("expected empty doc to fall back to default, got %+v", resEmpty)
	}
}

func TestRegistrationTermsResolverTenantIsolationAndNoPublishedTerms(t *testing.T) {
	client := tests.New(t)
	_ = mailtest.New(client)
	propA := client.Create(factories.Property)
	propB := client.Create(factories.Property)
	ownerB := client.Create(factories.OwnerOf(propB))
	ctx := client.Context()
	if err := ledger.SeedDefaultRegistrationTerms(ctx, &propA); err != nil {
		t.Fatal(err)
	}
	if err := ledger.SeedDefaultRegistrationTerms(ctx, &propB); err != nil {
		t.Fatal(err)
	}

	// Cross-property document is rejected by CreateUnitType and never resolved even if forced in DB.
	foreignDoc, err := ledger.CreateTermsDocument(ctx, &propB, &ownerB, models.TermsKindRegistration, "Foreign")
	if err != nil {
		t.Fatal(err)
	}
	ownerA := client.Create(factories.OwnerOf(propA))
	if _, err := inventory.CreateUnitType(ctx, &propA, &ownerA, inventory.UnitTypeInput{
		Name: "Bad Link", MaxAdults: 2, BaseOccupancy: 2, TermsDocumentID: new(foreignDoc.ID),
	}); err == nil {
		t.Fatal("expected error linking cross-property terms document")
	}
	utA := client.Create(factories.UnitType.For("property", propA))
	_, _ = db.Exec(ctx, "update unit_types set terms_document_id = ? where id = ?", foreignDoc.ID, utA.ID)
	utA, _ = model.Find[models.UnitType](ctx, utA.ID)
	res, err := ledger.ResolveRegistrationTerms(ctx, &propA, &utA, nil, nil)
	if err != nil || res == nil || res.Document.PropertyID != propA.ID {
		t.Fatalf("expected propA's own document, got %+v err=%v", res, err)
	}

	// Confirmation letter never resolves as registration terms, and no published terms resolves to nil.
	_, _ = db.Exec(ctx, "delete from terms_documents where property_id = ?", propA.ID)
	letterDoc, err := ledger.CreateTermsDocument(ctx, &propA, &ownerA, models.TermsKindConfirmationLetter, "Confirmation")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = db.Exec(ctx, "update unit_types set terms_document_id = ? where id = ?", letterDoc.ID, utA.ID)
	utA, _ = model.Find[models.UnitType](ctx, utA.ID)
	resNil, err := ledger.ResolveRegistrationTerms(ctx, &propA, &utA, nil, nil)
	if err != nil || resNil != nil {
		t.Fatalf("expected nil when only confirmation letter exists, got %+v err=%v", resNil, err)
	}
}

func setupVillaTermsStay(t *testing.T, client *laraveltest.Client) (models.Property, models.User, models.TermsDocument, ledger.ActiveTermsView, models.Stay) {
	t.Helper()
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	ctx := client.Context()
	if err := ledger.SeedDefaultRegistrationTerms(ctx, &prop); err != nil {
		t.Fatal(err)
	}
	villaDoc, err := ledger.CreateTermsDocument(ctx, &prop, &owner, models.TermsKindRegistration, "Villa")
	if err != nil {
		t.Fatal(err)
	}
	msV2, err := ledger.PublishRegistrationTerms(ctx, &prop, &owner, villaDoc.ID, models.LocaleMalay,
		"Syarat Vila", "Tiada parti di {{property_name}} selepas 10 malam.", []string{"Saya setuju syarat vila."})
	if err != nil {
		t.Fatal(err)
	}
	ut, err := inventory.CreateUnitType(ctx, &prop, &owner, inventory.UnitTypeInput{
		Name: "Pool Villa", MaxAdults: 4, BaseOccupancy: 2, TermsDocumentID: new(villaDoc.ID),
	})
	if err != nil {
		t.Fatal(err)
	}
	unit := client.Create(factories.Unit.For("property", prop).For("unit_type", ut))
	plan := client.Create(factories.RatePlan.For("property", prop).For("unit_type", ut))
	stay, err := ledger.CreateStay(ctx, &prop, &owner, ledger.CreateStayInput{
		UnitTypeID: ut.ID, UnitID: new(unit.ID), RatePlanID: plan.ID,
		ArrivalDate: prop.BusinessDate.AddDays(1), DepartureDate: prop.BusinessDate.AddDays(3),
		Adults: 2, GuestName: "Farah Nadiah",
	})
	if err != nil {
		t.Fatal(err)
	}
	return prop, owner, villaDoc, msV2, stay
}

func TestGuestAndStaffRegistrationCardLocaleSwitchingFrozenSnapshotAndPDF(t *testing.T) {
	client := tests.New(t)
	_ = mailtest.New(client)
	prop, owner, villaDoc, msV2, stay := setupVillaTermsStay(t, client)
	ctx := client.Context()

	exp := time.Now().Add(core.GuestLinkLifetime)
	msURL, _ := urls.TemporarySignedRouteUntil(ctx, "guest.registration-card.show", exp, "code", prop.Code, "stay", stay.ID, "locale", "ms")
	signURL, _ := urls.TemporarySignedRouteUntil(ctx, "guest.registration-card.sign", exp, "code", prop.Code, "stay", stay.ID)

	client.Get(msURL).AssertOK().AssertInertia("Guest/RegistrationCard").
		AssertProp("locale", "ms").AssertProp("terms.terms.title", "Syarat Vila").AssertProp("terms.terms.version", 2)

	client.Upload(signURL, url.Values{
		"locale": {"ms"}, "signer_name": {"Farah Nadiah"}, "ticked_item_ids[0]": {strconv.FormatInt(msV2.Items[0].ID, 10)},
	}, webtest.File{Field: "signature", Name: "sig.png", Content: tinyPNGBytes()}).
		AssertValid().AssertRedirectContains("/registration-card")

	guest, _ := model.Find[models.Guest](ctx, stay.GuestID)
	if guest.PreferredLocale == nil || *guest.PreferredLocale != models.LocaleMalay {
		t.Fatalf("expected guest preferred_locale=ms after signing, got %v", guest.PreferredLocale)
	}

	if _, err := ledger.PublishRegistrationTerms(ctx, &prop, &owner, villaDoc.ID, models.LocaleMalay,
		"Syarat Vila Baru v3", "Teks baharu v3.", []string{"Item baharu."}); err != nil {
		t.Fatal(err)
	}
	card, _ := model.Query[models.RegistrationCard]().WhereEq("stay_id", stay.ID).WhereEq("status", models.RegistrationSigned).First(ctx)
	if card.Snapshot == nil || card.Snapshot.V.TermsVersion != 2 || card.Snapshot.V.TermsLocale != "ms" || card.Snapshot.V.TermsDocumentName != "Villa" {
		t.Fatalf("expected frozen v2 ms Villa snapshot, got %+v", card.Snapshot)
	}
	pdfRes := client.ActingAs(&owner).Get(fmt.Sprintf("/p/%s/stays/%d/registration-card?format=pdf", prop.Code, stay.ID)).AssertOK()
	if !strings.HasPrefix(pdfRes.Body, "%PDF-") {
		t.Fatalf("expected valid PDF header")
	}

	otherDoc, _ := ledger.CreateTermsDocument(ctx, &prop, &owner, models.TermsKindRegistration, "Penthouse")
	otherUT, _ := inventory.CreateUnitType(ctx, &prop, &owner, inventory.UnitTypeInput{
		Name: "Penthouse Suite", MaxAdults: 4, BaseOccupancy: 2, TermsDocumentID: new(otherDoc.ID),
	})
	_, _ = db.Exec(ctx, "update stays set unit_type_id = ? where id = ?", otherUT.ID, stay.ID)
	updatedStay, _ := model.Find[models.Stay](ctx, stay.ID)
	if changed, err := guestapp.CardTermsChanged(ctx, &prop, updatedStay, card); err != nil || !changed {
		t.Fatalf("expected CardTermsChanged=true after unit type change, got %v err=%v", changed, err)
	}
	client.ActingAs(&owner).Get(fmt.Sprintf("/p/%s/stays/%d/registration-card", prop.Code, stay.ID)).
		AssertOK().AssertInertia("Stays/RegistrationCard").AssertProp("termsChanged", true)
}

func TestStaffSettingsCreateDocumentAndPublishMalayVersion(t *testing.T) {
	client := tests.New(t)
	_ = mailtest.New(client)
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	ctx := client.Context()

	client.ActingAs(&owner).Post("/p/"+prop.Code+"/settings/registration-card/documents", url.Values{
		"name": {"Cabin Rules"},
	}).AssertRedirectContains("/settings/registration-card?document_id=")
	cabinDoc, err := model.Query[models.TermsDocument]().WhereEq("property_id", prop.ID).WhereEq("name", "Cabin Rules").First(ctx)
	if err != nil {
		t.Fatalf("expected Cabin Rules document: %v", err)
	}
	client.ActingAs(&owner).Put("/p/"+prop.Code+"/settings/registration-card", url.Values{
		"document_id": {strconv.FormatInt(cabinDoc.ID, 10)}, "locale": {"ms"},
		"title": {"Peraturan Kabin"}, "body": {"Jaga kebersihan kabin."}, "checklist_lines": {"Saya faham peraturan kabin."},
	}).AssertRedirectContains("locale=ms")
	client.AssertDatabaseHas("registration_card_terms", db.Values{"terms_document_id": cabinDoc.ID, "locale": "ms", "version": 2})
}

func TestKioskRegistrationCardResolvesByAcceptLanguageAndUnitType(t *testing.T) {
	client := tests.New(t)
	_ = mailtest.New(client)
	f := fixtures.CreateStayFixture(client)
	ctx := client.Context()
	loc, _ := time.LoadLocation("Asia/Kuala_Lumpur")
	biz := f.Prop.BusinessDate
	now := time.Date(biz.Year, time.Month(biz.Month), biz.Day, 16, 0, 0, 0, loc)
	client.TravelTo(now)
	_ = feature.For(&f.Prop).Activate(ctx, features.Kiosks)
	_, _ = db.Exec(ctx, "insert into business_dates (property_id, date, status, opened_at) values (?, ?, 'open', ?) on conflict do nothing",
		f.Prop.ID, biz, now.Add(-6*time.Hour))
	created, err := kiosk.CreatePairing(ctx, &f.Prop, &f.User, "Lobby Kiosk")
	if err != nil {
		t.Fatal(err)
	}
	paired, err := kiosk.Pair(ctx, created.PairingCode, new("Kiosk-01"))
	if err != nil {
		t.Fatal(err)
	}
	dormDoc, _ := ledger.CreateTermsDocument(ctx, &f.Prop, &f.User, models.TermsKindRegistration, "Dorm")
	_, _ = ledger.PublishRegistrationTerms(ctx, &f.Prop, &f.User, dormDoc.ID, models.LocaleMalay,
		"Peraturan Dorm", "Senyap selepas 10 malam di {{property_name}}.", []string{"Setuju dorm."})
	_, _ = inventory.UpdateUnitType(ctx, &f.Prop, &f.User, f.UnitType.ID, inventory.UnitTypeInput{
		Name: f.UnitType.Name, MaxAdults: f.UnitType.MaxAdults, BaseOccupancy: f.UnitType.BaseOccupancy, TermsDocumentID: new(dormDoc.ID),
	})
	stay, err := ledger.CreateStay(ctx, &f.Prop, &f.User, ledger.CreateStayInput{
		UnitTypeID: f.UnitType.ID, UnitID: new(f.UnitA.ID), RatePlanID: f.Plan.ID,
		ArrivalDate: biz, DepartureDate: biz.AddDays(2), Adults: 1, GuestName: "Aisha Rahman",
	})
	if err != nil {
		t.Fatal(err)
	}

	base := fmt.Sprintf("/api/kiosk/v1/stays/%d/registration-card", stay.ID)
	enBody := client.WithToken(paired.Token).WithHeader("Accept-Language", "en").GetJSON(base).AssertOK().Body
	msBody := client.WithToken(paired.Token).WithHeader("Accept-Language", "ms").GetJSON(base).AssertOK().Body
	zhBody := client.WithToken(paired.Token).WithHeader("Accept-Language", "zh").GetJSON(base).AssertOK().Body
	if strings.Contains(msBody, "{{") || !strings.Contains(msBody, f.Prop.Name) || !strings.Contains(msBody, "Setuju dorm.") || enBody == msBody {
		t.Fatalf("unexpected en/ms kiosk terms: en=%s ms=%s", enBody, msBody)
	}
	if !strings.Contains(zhBody, `"terms_version":1`) {
		t.Fatalf("expected zh to fall back to en v1, got %s", zhBody)
	}

	sig := base64.StdEncoding.EncodeToString(tinyPNGBytes())
	client.WithToken(paired.Token).WithHeader("Accept-Language", "ms").
		PostJSON(base+"/sign", map[string]any{"terms_version": 1, "signature_png": sig}).AssertOK().AssertJSONPath("signed", false)
	client.WithToken(paired.Token).WithHeader("Accept-Language", "ms").
		PostJSON(base+"/sign", map[string]any{"terms_version": 2, "signature_png": sig}).AssertOK().AssertJSONPath("signed", true)
	guest, _ := model.Find[models.Guest](ctx, stay.GuestID)
	if guest.PreferredLocale == nil || *guest.PreferredLocale != models.LocaleMalay {
		t.Fatalf("expected kiosk signing to set preferred_locale=ms, got %v", guest.PreferredLocale)
	}
}
