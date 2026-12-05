package guestapp_test

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/notificationtest"
	"go.laravel.com/storage"
	"go.laravel.com/urls"
	"go.laravel.com/webtest"

	"app/actions/core"
	"app/actions/guestapp"
	"app/actions/ledger"
	"app/database/factories"
	"app/mails"
	"app/models"
	"app/notifications"
	"app/tests"
	"app/tests/fixtures"
)

func guestTestStay(t *testing.T, client *laraveltest.Client, prop models.Property, owner models.User) models.Stay {
	t.Helper()
	ut := client.Create(factories.UnitType.For("property", prop))
	unit := client.Create(factories.Unit.For("property", prop).For("unit_type", ut))
	plan := client.Create(factories.RatePlan.For("property", prop).For("unit_type", ut))
	email := "guest.portal@example.test"
	stay, err := ledger.CreateStay(client.Context(), &prop, &owner, ledger.CreateStayInput{
		UnitTypeID: ut.ID, UnitID: new(unit.ID), RatePlanID: plan.ID,
		ArrivalDate: prop.BusinessDate.AddDays(1), DepartureDate: prop.BusinessDate.AddDays(3),
		Adults: 2, GuestName: "Siti Aminah", GuestEmail: &email,
	})
	if err != nil {
		t.Fatal(err)
	}
	return stay
}

func TestGuestPreCheckInSignedLinkIsolationAndSpecificErrors(t *testing.T) {
	client := tests.New(t)
	_ = mailtest.New(client)
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	stay := guestTestStay(t, client, prop, owner)

	signedURL, err := core.BuildGuestPreCheckInURL(client.Context(), &prop, stay.ID)
	if err != nil {
		t.Fatal(err)
	}

	// 1. Works without any staff session and renders Guest/PreCheckIn.
	client.Get(signedURL).AssertOK().AssertInertia("Guest/PreCheckIn").
		AssertProp("stay.reference", stay.Reference).
		AssertProp("guest.name", "Siti Aminah").
		AssertProp("auth.user", nil)

	// 2. Even if a staff user is signed in, guest portal strips auth.user so staff data never leaks.
	client.ActingAs(&owner).Get(signedURL).AssertOK().AssertInertia("Guest/PreCheckIn").
		AssertProp("auth.user", nil)

	// 3. Unsigned or tampered link returns 403 with specific error.
	client.Get(fmt.Sprintf("/guest/%s/stays/%d/pre-check-in", prop.Code, stay.ID)).
		AssertStatus(403).AssertInertia("Guest/Error").
		AssertProp("heading", "Invalid link")

	// 4. Expired link returns 403 with specific next-step error.
	client.Travel(8 * 24 * time.Hour)
	client.Get(signedURL).AssertStatus(403).AssertInertia("Guest/Error").
		AssertProp("heading", "Link expired").
		AssertProp("message", "This link expired. Ask your host for a new pre-check-in link.")
}

func TestGuestPreCheckInInactiveStayErrors(t *testing.T) {
	client := tests.New(t)
	_ = mailtest.New(client)
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	cancelledStay := guestTestStay(t, client, prop, owner)
	checkedOutStay := guestTestStay(t, client, prop, owner)

	_, _ = ledger.TransitionStayStatus(client.Context(), &prop, &owner, cancelledStay.ID, models.StayCancelled)
	_, _ = ledger.TransitionStayStatus(client.Context(), &prop, &owner, checkedOutStay.ID, models.StayCheckedIn)
	_, _ = ledger.TransitionStayStatus(client.Context(), &prop, &owner, checkedOutStay.ID, models.StayCheckedOut)

	cancelLink, _ := core.BuildGuestPreCheckInURL(client.Context(), &prop, cancelledStay.ID)
	outLink, _ := core.BuildGuestPreCheckInURL(client.Context(), &prop, checkedOutStay.ID)

	client.Get(cancelLink).AssertStatus(410).AssertInertia("Guest/Error").
		AssertProp("heading", "Booking inactive")
	client.Get(outLink).AssertStatus(410).AssertInertia("Guest/Error").
		AssertProp("heading", "Stay ended")
}

func TestGuestPreCheckInDetailsAndEncryptedIDUpload(t *testing.T) {
	client := tests.New(t)
	_ = mailtest.New(client)
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	stay := guestTestStay(t, client, prop, owner)
	exp := time.Now().Add(core.GuestLinkLifetime)

	postDetails, err := urls.TemporarySignedRouteUntil(client.Context(), "guest.pre-check-in.store", exp, "code", prop.Code, "stay", stay.ID)
	if err != nil {
		t.Fatal(err)
	}
	postDoc, err := urls.TemporarySignedRouteUntil(client.Context(), "guest.pre-check-in.documents.store", exp, "code", prop.Code, "stay", stay.ID)
	if err != nil {
		t.Fatal(err)
	}

	// Update allowed guest profile fields + arrival details.
	client.Post(postDetails, url.Values{
		"name":                  {"Siti Aminah Binti Ali"},
		"email":                 {"siti.ali@example.test"},
		"phone":                 {"+60123456789"},
		"nationality_code":      {"MY"},
		"vehicle_plate":         {"WXY 4821"},
		"expected_arrival_time": {"15:30"},
		"remarks":               {"Need baby cot"},
	}).AssertRedirectContains("/pre-check-in")

	guest, _ := model.Find[models.Guest](client.Context(), stay.GuestID)
	if guest.Name != "Siti Aminah Binti Ali" || guest.NationalityCode == nil || *guest.NationalityCode != "MY" {
		t.Fatalf("expected updated guest profile, got %+v", guest)
	}

	// Upload MyKad + private PNG scan; verify encryption, private scan, and zero ID number in logs.
	pngBytes := []byte("\x89PNG\r\n\x1a\nfake-mykad-scan")
	client.Upload(
		postDoc,
		url.Values{"doc_type": {"mykad"}, "number": {"920304-10-5678"}},
		webtest.File{Field: "front_scan", Name: "mykad.png", Content: pngBytes},
	).AssertRedirectContains("/pre-check-in")

	doc, err := model.Query[models.GuestIdentityDocument]().WhereEq("guest_id", stay.GuestID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(doc.NumberEncrypted, "920304") || doc.MaskedNumber() != "•••• 5678" || !doc.HasFrontScan() {
		t.Fatalf("expected encrypted MyKad with scan, got enc=%q masked=%q", doc.NumberEncrypted, doc.MaskedNumber())
	}

	leaks, err := db.SelectOne[int64](client.Context(), "select count(*) from activity_logs where properties::text like '%920304%'")
	if err != nil || leaks > 0 {
		t.Fatalf("ID number leaked into activity_logs: count=%d err=%v", leaks, err)
	}
}

func TestGuestRegistrationCardSigningFreezesSnapshotAndNotifiesStaff(t *testing.T) {
	client := tests.New(t)
	_ = mailtest.New(client)
	notifs := notificationtest.New(client)
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	stay := guestTestStay(t, client, prop, owner)
	exp := time.Now().Add(core.GuestLinkLifetime)

	cardURL, _ := urls.TemporarySignedRouteUntil(client.Context(), "guest.registration-card.show", exp, "code", prop.Code, "stay", stay.ID)
	signURL, _ := urls.TemporarySignedRouteUntil(client.Context(), "guest.registration-card.sign", exp, "code", prop.Code, "stay", stay.ID)
	postDetails, _ := urls.TemporarySignedRouteUntil(client.Context(), "guest.pre-check-in.store", exp, "code", prop.Code, "stay", stay.ID)

	client.Get(cardURL).AssertOK().AssertInertia("Guest/RegistrationCard").
		AssertProp("card.isSigned", false)

	terms, err := ledger.ActiveRegistrationTerms(client.Context(), &prop)
	if err != nil || len(terms.Items) == 0 {
		t.Fatalf("expected default active registration terms, got %+v (err=%v)", terms, err)
	}

	// Incomplete checklist is refused.
	client.From(cardURL).Post(signURL, url.Values{
		"signer_name":        {"Siti Aminah"},
		"ticked_item_ids[0]": {strconv.FormatInt(terms.Items[0].ID, 10)},
	}).AssertInvalid("ticked_item_ids")

	// Ticking every item + uploading PNG signature succeeds, freezes snapshot, stores PNG privately, notifies staff.
	vals := url.Values{"signer_name": {"Siti Aminah"}, "marketing_consent": {"true"}}
	for i, item := range terms.Items {
		vals.Set(fmt.Sprintf("ticked_item_ids[%d]", i), strconv.FormatInt(item.ID, 10))
	}
	sigPNG := []byte("\x89PNG\r\n\x1a\nfake-signature-png-bytes")
	client.Upload(
		signURL, vals,
		webtest.File{Field: "signature", Name: "signature.png", Content: sigPNG},
	).AssertValid().AssertRedirectContains("/registration-card")

	card, err := model.Query[models.RegistrationCard]().WhereEq("stay_id", stay.ID).First(client.Context())
	if err != nil || card.Status != models.RegistrationSigned || card.Snapshot == nil || card.SignaturePath == nil {
		t.Fatalf("expected signed registration card with frozen snapshot and private signature, got %+v (err=%v)", card, err)
	}
	if _, err := storage.Get(client.Context(), *card.SignaturePath); err != nil {
		t.Fatalf("expected signature PNG stored privately at %s: %v", *card.SignaturePath, err)
	}
	notifs.AssertSent(func(sent notificationtest.Sent[notifications.PreCheckInCompleted]) bool {
		return sent.Notification.StayID == stay.ID
	})

	// Once signed, guest cannot edit details anymore.
	client.From(cardURL).Post(postDetails, url.Values{
		"name": {"Should Be Refused"},
	}).AssertInvalid("name")
}

func TestGuestPreCheckInRateLimiting(t *testing.T) {
	client := tests.New(t)
	_ = mailtest.New(client)
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	stay := guestTestStay(t, client, prop, owner)
	link, _ := core.BuildGuestPreCheckInURL(client.Context(), &prop, stay.ID)

	for i := 0; i < 30; i++ {
		client.Get(link).AssertOK()
	}
	client.Get(link).AssertStatus(429)
}

func TestRegistrationCardStaffWorkflowPermissionsAndCrossProperty(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	propA := client.Create(factories.Property)
	propB := client.Create(factories.Property)
	ownerA := client.Create(factories.OwnerOf(propA))
	ownerB := client.Create(factories.OwnerOf(propB))
	opsA := fixtures.CreateStaffWithRole(t, client, propA, models.RoleOperations)
	cleanerA := fixtures.CreateStaffWithRole(t, client, propA, models.RoleCleaning)

	stayA := guestTestStay(t, client, propA, ownerA)
	stayB := guestTestStay(t, client, propB, ownerB)

	// Staff sends pre-check-in link by email -> queues PreArrival mail with signed link.
	client.ActingAs(&ownerA).Post(fmt.Sprintf("/p/%s/stays/%d/pre-check-in-link", propA.Code, stayA.ID), url.Values{
		"send_email": {"true"},
	}).AssertRedirectContains("/registration-card")
	emails.AssertQueued(func(m mails.PreArrival, email mail.QueuedEmail) bool {
		return m.Reference == stayA.Reference && strings.Contains(m.ActionURL, "/guest/"+propA.Code+"/stays/")
	})

	// View card, sign via action, then void card with reason; update house rules terms.
	client.ActingAs(&ownerA).Get(fmt.Sprintf("/p/%s/stays/%d/registration-card", propA.Code, stayA.ID)).AssertOK()
	terms, _ := ledger.ActiveRegistrationTerms(client.Context(), &propA)
	ids := make([]int64, len(terms.Items))
	for i, it := range terms.Items {
		ids[i] = it.ID
	}
	cardA, err := guestapp.SignRegistrationCard(client.Context(), &propA, stayA, guestapp.SignRegistrationCardInput{
		SignerName: "Siti Aminah", TickedItemIDs: ids,
	})
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&ownerA).Post(
		fmt.Sprintf("/p/%s/stays/%d/registration-cards/%d/void", propA.Code, stayA.ID, cardA.ID),
		url.Values{"reason": {"Guest requested re-sign with updated passport"}},
	).AssertRedirectContains("/registration-card")

	voided, _ := model.Find[models.RegistrationCard](client.Context(), cardA.ID)
	if voided.Status != models.RegistrationVoid {
		t.Fatalf("expected void card, got %s", voided.Status)
	}

	// Update registration card house rules settings (bumps version to 2).
	client.ActingAs(&ownerA).Get("/p/" + propA.Code + "/settings/registration-card").AssertOK()
	client.ActingAs(&ownerA).Put("/p/"+propA.Code+"/settings/registration-card", url.Values{
		"title":           {"Updated house rules"},
		"body":            {"No smoking and quiet hours after 10 PM."},
		"checklist_lines": {"I agree to house rules\nI confirm my details"},
	}).AssertRedirect("/p/" + propA.Code + "/settings/registration-card")
	updatedTerms, _ := ledger.ActiveRegistrationTerms(client.Context(), &propA)
	if updatedTerms.Terms.Version != 2 || len(updatedTerms.Items) != 2 {
		t.Fatalf("expected version 2 with 2 items, got v%d items=%d", updatedTerms.Terms.Version, len(updatedTerms.Items))
	}

	// Permission enforcement (403) and cross-property isolation (404).
	cardB, _ := guestapp.PrepareRegistrationCard(client.Context(), &propB, stayB)
	client.ActingAs(&cleanerA).Get(fmt.Sprintf("/p/%s/stays/%d/registration-card", propA.Code, stayA.ID)).AssertStatus(403)
	client.ActingAs(&cleanerA).Post(fmt.Sprintf("/p/%s/stays/%d/pre-check-in-link", propA.Code, stayA.ID), nil).AssertStatus(403)
	client.ActingAs(&opsA).Post(fmt.Sprintf("/p/%s/stays/%d/registration-cards/%d/void", propA.Code, stayA.ID, cardA.ID), url.Values{"reason": {"No"}}).AssertStatus(403)
	client.ActingAs(&opsA).Get("/p/" + propA.Code + "/settings/registration-card").AssertStatus(403)
	client.ActingAs(&opsA).Put("/p/"+propA.Code+"/settings/registration-card", url.Values{"title": {"X"}, "body": {"Y"}}).AssertStatus(403)

	client.ActingAs(&ownerA).Get(fmt.Sprintf("/p/%s/stays/%d/registration-card", propA.Code, stayB.ID)).AssertNotFound()
	client.ActingAs(&ownerA).Post(fmt.Sprintf("/p/%s/stays/%d/pre-check-in-link", propA.Code, stayB.ID), nil).AssertNotFound()
	client.ActingAs(&ownerA).Post(fmt.Sprintf("/p/%s/stays/%d/registration-cards/%d/void", propA.Code, stayB.ID, cardB.ID), url.Values{"reason": {"Hack"}}).AssertNotFound()
}
