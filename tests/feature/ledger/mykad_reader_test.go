package ledger_test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/actions/ledger"
	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func tinyJPEGDataURL(t *testing.T) (string, []byte) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 120, G: 80, B: 200, A: 255})
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		t.Fatal(err)
	}
	raw := buf.Bytes()
	return "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(raw), raw
}

func TestMyKadDeskIngestCreatesMatchesConflictsAndStoresEncryptedWithPrivatePortrait(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	_ = client.Create(factories.OwnerOf(prop))
	ops := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOperations)
	dataURL, jpegBytes := tinyJPEGDataURL(t)
	scanURL := "/p/" + prop.Code + "/guests/mykad-scans"

	// 1. First scan (no matching guest) -> 201 Created, creates guest + encrypted MyKad + private portrait.
	resp := client.ActingAs(&ops).PostJSON(scanURL, map[string]any{
		"name":          "AHMAD BIN ALI",
		"ic_number":     "900101-14-1234",
		"date_of_birth": "1990-01-01",
		"gender":        "male",
		"address_line1": "NO 12 JALAN AMPANG",
		"address_line2": "TAMAN AMPANG",
		"city":          "KUALA LUMPUR",
		"state":         "WILAYAH PERSEKUTUAN",
		"postal_code":   "50450",
		"photo_base64":  dataURL,
	})
	if resp.Status != http.StatusCreated {
		t.Fatalf("expected 201, got %d body=%s", resp.Status, resp.Body)
	}
	resp.AssertHeader("Cache-Control", "no-store").
		AssertJSONPath("created", true).
		AssertJSONPath("matched", false).
		AssertJSONPath("guest.name", "AHMAD BIN ALI").
		AssertJSONPath("guest.nationality_code", "MY").
		AssertJSONPath("guest.country_code", "MY").
		AssertJSONPath("document.doc_type", "mykad").
		AssertJSONPath("document.masked_number", "•••• 1234").
		AssertJSONPath("document.issuing_country_code", "MY").
		AssertJSONPath("document.has_front_scan", true)

	// Response must never echo plaintext IC number or base64 portrait.
	if strings.Contains(resp.Body, "900101") || strings.Contains(resp.Body, dataURL[:20]) {
		t.Fatal("plaintext IC or portrait leaked in JSON response")
	}

	var parsed struct {
		Guest    models.Guest `json:"guest"`
		Document struct {
			ID int64 `json:"id"`
		} `json:"document"`
	}
	if err := json.Unmarshal([]byte(resp.Body), &parsed); err != nil {
		t.Fatal(err)
	}
	assertMyKadStoredPrivately(t, client, prop, ops, parsed.Guest.ID, parsed.Document.ID, jpegBytes)
}

func assertMyKadStoredPrivately(t *testing.T, client *laraveltest.Client, prop models.Property, ops models.User, guestID, docID int64, jpegBytes []byte) {
	t.Helper()
	ctx := client.Context()
	doc, err := model.Find[models.GuestIdentityDocument](ctx, docID)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(doc.NumberEncrypted, "900101") || doc.NumberLast4 != "1234" || !doc.HasFrontScan() {
		t.Fatalf("expected encrypted IC and front scan, got %+v", doc)
	}
	storedBytes, err := storage.Get(ctx, *doc.FrontScanPath)
	if err != nil || !bytes.Equal(storedBytes, jpegBytes) {
		t.Fatalf("portrait bytes not stored privately: err=%v len=%d", err, len(storedBytes))
	}
	client.ActingAs(&ops).PostJSON(fmt.Sprintf("/p/%s/guests/%d/documents/%d/reveals", prop.Code, guestID, doc.ID), nil).
		AssertOK().AssertJSONPath("number", "900101-14-1234")
	scanResp := client.ActingAs(&ops).Get(fmt.Sprintf("/p/%s/guests/%d/documents/%d/scans/front", prop.Code, guestID, doc.ID)).
		AssertOK().AssertHeader("Content-Type", "image/jpeg")
	if !bytes.Equal([]byte(scanResp.Body), jpegBytes) {
		t.Fatal("streamed portrait bytes differ from uploaded MyKad portrait")
	}
	foundGuests, err := ledger.SearchGuests(ctx, prop.ID, "900101-14-1234", true)
	if err != nil || len(foundGuests) != 1 || foundGuests[0].ID != guestID {
		t.Fatalf("expected blind-index guest search to match scanned MyKad, got %+v (%v)", foundGuests, err)
	}
	leaks, _ := db.SelectOne[int64](ctx, "select count(*) from activity_logs where properties::text like '%900101%' or properties::text like '%AHMAD%'")
	if leaks != 0 {
		t.Fatalf("PII leaked into activity_logs (%d rows)", leaks)
	}
}

func TestMyKadDeskIngestMatchesDeduplicatesAndDetectsConflicts(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	ops := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOperations)
	scanURL := "/p/" + prop.Code + "/guests/mykad-scans"

	email := "ahmad@example.test"
	phone := "+60123456789"
	existing, err := ledger.CreateGuest(ctx, &prop, &owner, ledger.GuestInput{Name: "AHMAD BIN ALI", Email: &email, Phone: &phone})
	if err != nil {
		t.Fatal(err)
	}
	_, err = ledger.AddIdentityDocument(ctx, &prop, &owner, existing.ID, ledger.IdentityDocumentInput{
		DocType: models.DocMyKad, Number: "900101-14-1234",
	})
	if err != nil {
		t.Fatal(err)
	}

	// Re-scanning same MyKad matches existing guest (200), deduplicates MyKad doc, and keeps existing fields.
	client.ActingAs(&ops).PostJSON(scanURL, map[string]any{
		"name":      "DIFFERENT SPELLING",
		"ic_number": "900101141234",
	}).AssertOK().AssertJSONPath("matched", true).AssertJSONPath("created", false).AssertJSONPath("guest.id", existing.ID)
	reloaded, _ := model.Find[models.Guest](ctx, existing.ID)
	if reloaded.Name != "AHMAD BIN ALI" || reloaded.Email == nil || *reloaded.Email != email || reloaded.Phone == nil || *reloaded.Phone != phone {
		t.Fatalf("matched scan should keep existing name/email/phone: %+v", reloaded)
	}
	docCount, _ := db.SelectOne[int64](ctx, "select count(*) from guest_identity_documents where guest_id = ?", existing.ID)
	if docCount != 1 {
		t.Fatalf("expected deduplicated MyKad document count 1, got %d", docCount)
	}

	// Duplicate guests sharing the same MyKad IC -> 409 multiple_guests_matched with candidates.
	dupGuest, _ := ledger.CreateGuest(ctx, &prop, &owner, ledger.GuestInput{Name: "Ahmad Duplicate"})
	_, _ = ledger.AddIdentityDocument(ctx, &prop, &owner, dupGuest.ID, ledger.IdentityDocumentInput{
		DocType: models.DocMyKad, Number: "900101-14-1234",
	})
	conflict := client.ActingAs(&ops).PostJSON(scanURL, map[string]any{
		"name": "AHMAD BIN ALI", "ic_number": "900101-14-1234",
	})
	if conflict.Status != http.StatusConflict {
		t.Fatalf("expected 409 on multiple matches, got %d body=%s", conflict.Status, conflict.Body)
	}
	conflict.AssertJSONPath("error.code", "multiple_guests_matched").AssertJSONPath("error.candidates.0.id", existing.ID)
}

func TestMyKadApplyToChosenGuestValidationClosedProfilesPermissionsAndTenant404(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	dataURL, _ := tinyJPEGDataURL(t)

	email := "keep@example.test"
	phone := "+60198887777"
	guest, err := ledger.CreateGuest(ctx, &prop, &owner, ledger.GuestInput{
		Name: "Walk In", Email: &email, Phone: &phone,
	})
	if err != nil {
		t.Fatal(err)
	}
	guestScanURL := fmt.Sprintf("/p/%s/guests/%d/mykad-scans", prop.Code, guest.ID)

	// Applying to a chosen guest replaces card fields, preserves email & phone, and attaches MyKad + portrait.
	client.ActingAs(&owner).PostJSON(guestScanURL, map[string]any{
		"name":          "SITI NURHALIZA",
		"ic_number":     "880512-08-5678",
		"date_of_birth": "1988-05-12",
		"gender":        "female",
		"address_line1": "10 JALAN IPOH",
		"city":          "IPOH",
	}).AssertOK().AssertJSONPath("guest.name", "SITI NURHALIZA").AssertJSONPath("document.has_front_scan", false)

	// Second scan with portrait attaches portrait to existing MyKad document without creating a second row.
	client.ActingAs(&owner).PostJSON(guestScanURL, map[string]any{
		"name":         "SITI NURHALIZA",
		"ic_number":    "880512085678",
		"photo_base64": dataURL,
	}).AssertOK().AssertJSONPath("document.has_front_scan", true)

	reloaded, _ := model.Find[models.Guest](ctx, guest.ID)
	if reloaded.Email == nil || *reloaded.Email != email || reloaded.Phone == nil || *reloaded.Phone != phone {
		t.Fatalf("email and phone must be preserved: %+v", reloaded)
	}
	docCount, _ := db.SelectOne[int64](ctx, "select count(*) from guest_identity_documents where guest_id = ?", guest.ID)
	if docCount != 1 {
		t.Fatalf("expected 1 MyKad doc after portrait attach, got %d", docCount)
	}
}

func TestMyKadValidationClosedProfilesPermissionsAndTenant404(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	guest, _ := ledger.CreateGuest(ctx, &prop, &owner, ledger.GuestInput{Name: "Target Guest"})
	guestScanURL := fmt.Sprintf("/p/%s/guests/%d/mykad-scans", prop.Code, guest.ID)

	// Invalid IC number & fake non-image base64 portrait rejected (422).
	client.ActingAs(&owner).From(guestScanURL).PostJSON(guestScanURL, map[string]any{
		"name": "Bad IC", "ic_number": "12345",
	}).AssertInvalid("ic_number")
	client.ActingAs(&owner).From(guestScanURL).PostJSON(guestScanURL, map[string]any{
		"name": "Bad Photo", "ic_number": "880512085678",
		"photo_base64": "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString([]byte("<html>not an image</html>")),
	}).AssertInvalid("photo_base64")

	// Anonymized guest refused; merged guest 404.
	anonGuest, _ := ledger.CreateGuest(ctx, &prop, &owner, ledger.GuestInput{Name: "Anon"})
	_, _ = ledger.AnonymizeGuest(ctx, &prop, &owner, anonGuest.ID)
	anonURL := fmt.Sprintf("/p/%s/guests/%d/mykad-scans", prop.Code, anonGuest.ID)
	client.ActingAs(&owner).From(anonURL).PostJSON(anonURL, map[string]any{
		"name": "Should Fail", "ic_number": "900101141234",
	}).AssertInvalid("guest")

	dup, _ := ledger.CreateGuest(ctx, &prop, &owner, ledger.GuestInput{Name: "Merged Away"})
	_ = ledger.MergeGuests(ctx, &prop, &owner, guest.ID, dup.ID)
	client.ActingAs(&owner).PostJSON(fmt.Sprintf("/p/%s/guests/%d/mykad-scans", prop.Code, dup.ID), map[string]any{
		"name": "Should 404", "ic_number": "900101141234",
	}).AssertNotFound()

	// Permissions: cleaning, finance, and single-permission custom roles get 403.
	for _, role := range []models.DefaultRole{models.RoleCleaning, models.RoleFinance} {
		staff := fixtures.CreateStaffWithRole(t, client, prop, role)
		client.ActingAs(&staff).PostJSON(guestScanURL, map[string]any{"name": "X", "ic_number": "900101141234"}).AssertForbidden()
		client.ActingAs(&staff).PostJSON("/p/"+prop.Code+"/guests/mykad-scans", map[string]any{"name": "X", "ic_number": "900101141234"}).AssertForbidden()
	}
	manageOnly := createStaffWithSinglePerm(t, client, prop, "Manage Only", models.PermGuestsManage)
	docsOnly := createStaffWithSinglePerm(t, client, prop, "Docs Only", models.PermGuestsViewDocuments)
	for _, staff := range []models.User{manageOnly, docsOnly} {
		client.ActingAs(&staff).PostJSON(guestScanURL, map[string]any{"name": "X", "ic_number": "900101141234"}).AssertForbidden()
		client.ActingAs(&staff).PostJSON("/p/"+prop.Code+"/guests/mykad-scans", map[string]any{"name": "X", "ic_number": "900101141234"}).AssertForbidden()
	}

	// Cross-property guest returns 404.
	otherProp := client.Create(factories.Property)
	otherGuest := client.Create(factories.Guest.For("property", otherProp))
	client.ActingAs(&owner).PostJSON(fmt.Sprintf("/p/%s/guests/%d/mykad-scans", prop.Code, otherGuest.ID), map[string]any{
		"name": "Foreign", "ic_number": "900101141234",
	}).AssertNotFound()
}

func TestMyKadReaderDownloadRedirects(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"MYKAD_READER_VERSION":          "9.8.7",
		"MYKAD_READER_RELEASE_BASE_URL": "https://downloads.roommah.test/mykad-reader",
	}))

	client.WithoutRedirects().Get("/downloads/mykad-reader/windows").
		AssertRedirect("https://downloads.roommah.test/mykad-reader/v9.8.7/roommah-mykad-reader-setup-v9.8.7.exe")
	client.WithoutRedirects().Get("/downloads/mykad-reader/mac").
		AssertRedirect("https://downloads.roommah.test/mykad-reader/v9.8.7/roommah-mykad-reader-v9.8.7.pkg")
	client.Get("/downloads/mykad-reader/linux").AssertNotFound()
}

func createStaffWithSinglePerm(t *testing.T, client *laraveltest.Client, prop models.Property, roleName string, perm models.Permission) models.User {
	t.Helper()
	role := models.Role{PropertyID: prop.ID, Name: roleName}
	if err := model.Create(client.Context(), &role); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(client.Context(), "insert into role_permissions (role_id, permission) values (?, ?)", role.ID, perm); err != nil {
		t.Fatal(err)
	}
	u := client.Create(factories.User.State(factories.ForProperty(prop)))
	fixtures.AttachMembership(t, client, prop, u, role)
	return u
}
