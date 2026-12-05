package ledger_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions/ledger"
	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestGuestProfileVIPBlacklistNotesAndPDPAAnonymization(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOwner)

	client.ActingAs(&owner).Post("/p/"+prop.Code+"/guests", url.Values{
		"name": {"Aina Farhana"}, "email": {"aina@example.com"}, "phone": {"+60123456789"},
	}).AssertRedirectContains("/p/" + prop.Code + "/guests/")

	guest, err := model.Query[models.Guest]().WhereEq("property_id", prop.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&owner).Post("/p/"+prop.Code+"/guests/"+fixtures.Itoa(guest.ID)+"/vip", nil).AssertRedirectContains("/guests/")
	client.ActingAs(&owner).Post("/p/"+prop.Code+"/guests/"+fixtures.Itoa(guest.ID)+"/blacklist", url.Values{
		"reason": {"Damaged furniture"},
	}).AssertRedirectContains("/guests/")
	client.ActingAs(&owner).Post("/p/"+prop.Code+"/guests/"+fixtures.Itoa(guest.ID)+"/notes", url.Values{
		"body": {"Prefers quiet corner unit"},
	}).AssertRedirectContains("/guests/")

	// PDPA archive clears PII, deletes notes, scrubs blacklist reason from logs, and blocks further edits.
	client.ActingAs(&owner).Post("/p/"+prop.Code+"/guests/"+fixtures.Itoa(guest.ID)+"/anonymizations", nil).
		AssertRedirect("/p/" + prop.Code + "/guests/" + fixtures.Itoa(guest.ID))

	archived, err := model.Find[models.Guest](client.Context(), guest.ID)
	if err != nil || !archived.IsAnonymized() || archived.Email != nil || archived.Phone != nil || archived.BlacklistReason != nil {
		t.Fatalf("expected guest PII scrubbed, got %+v (err=%v)", archived, err)
	}
	if !strings.HasPrefix(archived.Name, "Archived User #") {
		t.Fatalf("expected Archived User placeholder, got %q", archived.Name)
	}
	client.AssertDatabaseEmpty("guest_notes")

	// Archived guest refuses edits.
	client.ActingAs(&owner).From("/p/"+prop.Code+"/guests/"+fixtures.Itoa(guest.ID)).
		Put("/p/"+prop.Code+"/guests/"+fixtures.Itoa(guest.ID), url.Values{"name": {"Should Fail"}}).
		AssertInvalid("name")
}

func TestIdentityDocumentsEncryptAtRestStreamPrivatelyAndNeverLogNumber(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOwner)
	finance := fixtures.CreateStaffWithRole(t, client, prop, models.RoleFinance)
	guest, err := ledger.CreateGuest(client.Context(), &prop, &owner, ledger.GuestInput{Name: "Tan Wei Ming"})
	if err != nil {
		t.Fatal(err)
	}

	// Upload MyKad + private PNG scan.
	pngBytes := []byte("\x89PNG\r\n\x1a\nfake-png-scan-bytes")
	client.ActingAs(&owner).Upload(
		"/p/"+prop.Code+"/guests/"+fixtures.Itoa(guest.ID)+"/documents",
		url.Values{"doc_type": {"mykad"}, "number": {"900101-14-1234"}},
		webtest.File{Field: "front_scan", Name: "mykad.png", Content: pngBytes},
	).AssertRedirect("/p/" + prop.Code + "/guests/" + fixtures.Itoa(guest.ID))

	doc, err := model.Query[models.GuestIdentityDocument]().WhereEq("guest_id", guest.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(doc.NumberEncrypted, "900101") || doc.MaskedNumber() != "•••• 1234" {
		t.Fatalf("expected encrypted MyKad and masked last4, got enc=%q masked=%q", doc.NumberEncrypted, doc.MaskedNumber())
	}
	if doc.IssuingCountryCode == nil || *doc.IssuingCountryCode != "MY" {
		t.Fatalf("expected default MY issuing country for MyKad")
	}

	// Index returns masked number only; reveal returns formatted number and logs access WITHOUT the number.
	indexResp := client.ActingAs(&owner).Get("/p/" + prop.Code + "/guests/" + fixtures.Itoa(guest.ID) + "/documents").AssertOK()
	if strings.Contains(indexResp.Body, "900101") {
		t.Fatalf("plaintext ID number leaked in documents index response")
	}

	revealResp := client.ActingAs(&owner).Post("/p/"+prop.Code+"/guests/"+fixtures.Itoa(guest.ID)+"/documents/"+fixtures.Itoa(doc.ID)+"/reveals", nil).AssertOK()
	if !strings.Contains(revealResp.Body, "900101-14-1234") {
		t.Fatalf("expected formatted MyKad on reveal, got %s", revealResp.Body)
	}

	// Private scan streams with Cache-Control: no-store.
	scanResp := client.ActingAs(&owner).Get("/p/" + prop.Code + "/guests/" + fixtures.Itoa(guest.ID) + "/documents/" + fixtures.Itoa(doc.ID) + "/scans/front").AssertOK()
	if scanResp.Header.Get("Cache-Control") != "no-store" || scanResp.Body != string(pngBytes) {
		t.Fatalf("expected private no-store scan bytes, got header=%q len=%d", scanResp.Header.Get("Cache-Control"), len(scanResp.Body))
	}

	// Activity logs must never contain the ID number.
	leaks, err := db.SelectOne[int64](client.Context(), "select count(*) from activity_logs where properties::text like '%900101%'")
	if err != nil || leaks > 0 {
		t.Fatalf("ID number leaked into activity_logs: count=%d err=%v", leaks, err)
	}

	// Exact search by ID works for staff with guests.view-documents, NOT for Finance (lacks guests.view-documents).
	foundOwner, _ := ledger.SearchGuests(client.Context(), prop.ID, "900101-14-1234", true)
	foundFinance, _ := ledger.SearchGuests(client.Context(), prop.ID, "900101-14-1234", false)
	if len(foundOwner) != 1 || len(foundFinance) != 0 {
		t.Fatalf("expected blind-index search restricted to view-documents: owner=%d finance=%d", len(foundOwner), len(foundFinance))
	}

	// Finance without guests.view-documents gets 403 on document routes.
	client.ActingAs(&finance).Get("/p/" + prop.Code + "/guests/" + fixtures.Itoa(guest.ID) + "/documents").AssertStatus(403)
	client.ActingAs(&finance).Post("/p/"+prop.Code+"/guests/"+fixtures.Itoa(guest.ID)+"/documents/"+fixtures.Itoa(doc.ID)+"/reveals", nil).AssertStatus(403)
	client.ActingAs(&finance).Get("/p/" + prop.Code + "/guests/" + fixtures.Itoa(guest.ID) + "/documents/" + fixtures.Itoa(doc.ID) + "/scans/front").AssertStatus(403)
}

func TestGuestRoutesEnforcePermissionsAndCrossPropertyIsolation(t *testing.T) {
	client := tests.New(t)
	propA := client.Create(factories.Property)
	propB := client.Create(factories.Property)
	ownerA := fixtures.CreateStaffWithRole(t, client, propA, models.RoleOwner)
	ownerB := fixtures.CreateStaffWithRole(t, client, propB, models.RoleOwner)
	cleanerA := fixtures.CreateStaffWithRole(t, client, propA, models.RoleCleaning)
	opsA := fixtures.CreateStaffWithRole(t, client, propA, models.RoleOperations)

	guestB, _ := ledger.CreateGuest(client.Context(), &propB, &ownerB, ledger.GuestInput{Name: "Other Guest"})
	docB, _ := ledger.AddIdentityDocument(client.Context(), &propB, &ownerB, guestB.ID, ledger.IdentityDocumentInput{
		DocType: models.DocPassport, Number: "A12345678",
	})

	// Missing permissions -> 403.
	client.ActingAs(&cleanerA).Get("/p/" + propA.Code + "/guests").AssertStatus(403)
	client.ActingAs(&cleanerA).Post("/p/"+propA.Code+"/guests", url.Values{"name": {"X"}}).AssertStatus(403)
	client.ActingAs(&opsA).Post("/p/"+propA.Code+"/guests/"+fixtures.Itoa(guestB.ID)+"/blacklist", url.Values{"reason": {"No"}}).AssertStatus(403)
	client.ActingAs(&opsA).Post("/p/"+propA.Code+"/guests/"+fixtures.Itoa(guestB.ID)+"/anonymizations", nil).AssertStatus(403)

	// Cross-property IDs -> 404.
	client.ActingAs(&ownerA).Get("/p/" + propA.Code + "/guests/" + fixtures.Itoa(guestB.ID)).AssertNotFound()
	client.ActingAs(&ownerA).Put("/p/"+propA.Code+"/guests/"+fixtures.Itoa(guestB.ID), url.Values{"name": {"Hack"}}).AssertNotFound()
	client.ActingAs(&ownerA).Post("/p/"+propA.Code+"/guests/"+fixtures.Itoa(guestB.ID)+"/vip", nil).AssertNotFound()
	client.ActingAs(&ownerA).Post("/p/"+propA.Code+"/guests/"+fixtures.Itoa(guestB.ID)+"/blacklist", url.Values{"reason": {"Hack"}}).AssertNotFound()
	client.ActingAs(&ownerA).Post("/p/"+propA.Code+"/guests/"+fixtures.Itoa(guestB.ID)+"/anonymizations", nil).AssertNotFound()
	client.ActingAs(&ownerA).Get("/p/" + propA.Code + "/guests/" + fixtures.Itoa(guestB.ID) + "/documents").AssertNotFound()
	client.ActingAs(&ownerA).Post("/p/"+propA.Code+"/guests/"+fixtures.Itoa(guestB.ID)+"/documents/"+fixtures.Itoa(docB.ID)+"/reveals", nil).AssertNotFound()
	client.ActingAs(&ownerA).Delete("/p/" + propA.Code + "/guests/" + fixtures.Itoa(guestB.ID) + "/documents/" + fixtures.Itoa(docB.ID)).AssertNotFound()
}
