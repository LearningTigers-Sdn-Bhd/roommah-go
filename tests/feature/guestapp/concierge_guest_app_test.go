package guestapp_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/urls"

	"app/actions/core"
	"app/actions/guestapp"
	"app/actions/ledger"
	"app/database/factories"
	"app/features"
	"app/mails"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestConciergeStaffSettingsPermissionsAndTenantIsolation(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	_ = ledger.SeedPropertyDefaults(client.Context(), &prop)
	base := "/p/" + prop.Code + "/settings/concierge"

	// 1. Permissions: owner & manager manage concierge; operations & cleaning get 403.
	ops := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOperations)
	cleaner := fixtures.CreateStaffWithRole(t, client, prop, models.RoleCleaning)
	manager := fixtures.CreateStaffWithRole(t, client, prop, models.RoleManager)

	client.ActingAs(&ops).Get(base).AssertForbidden()
	client.ActingAs(&ops).PutJSON(base, map[string]any{"welcome_message": "Hi"}).AssertForbidden()
	client.ActingAs(&ops).PostJSON(base+"/wifi", map[string]any{"ssid": "Net", "is_active": true}).AssertForbidden()
	client.ActingAs(&ops).PutJSON(base+"/wifi/1", map[string]any{"ssid": "Net"}).AssertForbidden()
	client.ActingAs(&ops).Delete(base + "/wifi/1").AssertForbidden()
	client.ActingAs(&cleaner).Post(fmt.Sprintf("/p/%s/stays/1/concierge-link", prop.Code), nil).AssertForbidden()

	client.ActingAs(&manager).Get(base).AssertOK().AssertInertia("Settings/Concierge")
	client.ActingAs(&owner).PutJSON(base, map[string]any{
		"welcome_message":        "Welcome to Bangsar Loft",
		"arrival_instructions":   "Park at B2-14 and take lift A.",
		"departure_instructions": "Switch off AC before leaving.",
		"house_rules":            "No smoking indoors. Quiet hours after 10 PM.",
		"emergency_contact":      "+60 12-000 9999",
	}).AssertRedirect(base)

	// 2. Wi-Fi password encrypted at rest and never logged.
	client.ActingAs(&owner).PostJSON(base+"/wifi", map[string]any{
		"ssid": "Loft-5G", "password": "SuperSecretWifiPass99", "note": "Living room", "is_main": true, "is_active": true,
	}).AssertRedirect(base)
	wifi, err := model.Query[models.PropertyWifiNetwork]().WhereEq("property_id", prop.ID).First(client.Context())
	if err != nil || wifi.PasswordEncrypted == nil || strings.Contains(*wifi.PasswordEncrypted, "SuperSecretWifiPass99") {
		t.Fatalf("expected encrypted wifi password, got %+v (err=%v)", wifi, err)
	}
	leaks, _ := db.SelectOne[int64](client.Context(), "select count(*) from activity_logs where properties::text like '%SuperSecretWifiPass99%'")
	if leaks != 0 {
		t.Fatalf("wifi password leaked into activity_logs")
	}

	// 3. Cross-property 404 on Wi-Fi network & stay concierge-link.
	otherProp := client.Create(factories.Property)
	otherWifi, _ := guestapp.CreateWifiNetwork(client.Context(), &otherProp, nil, guestapp.WifiNetworkInput{SSID: "OtherNet", IsActive: true})
	otherStay := client.Create(factories.Stay.For("property", otherProp))
	client.ActingAs(&owner).PutJSON(fmt.Sprintf("%s/wifi/%d", base, otherWifi.ID), map[string]any{"ssid": "Hijack"}).AssertNotFound()
	client.ActingAs(&owner).Delete(fmt.Sprintf("%s/wifi/%d", base, otherWifi.ID)).AssertNotFound()
	client.ActingAs(&owner).Post(fmt.Sprintf("/p/%s/stays/%d/concierge-link", prop.Code, otherStay.ID), nil).AssertNotFound()

	// 4. Staff stay concierge link emails the signed stay URL.
	ut := client.Create(factories.UnitType.For("property", prop))
	u1 := client.Create(factories.Unit.For("property", prop).For("unit_type", ut))
	plan := client.Create(factories.RatePlan.For("property", prop).For("unit_type", ut))
	guestEmail := "stay.guest@example.test"
	stay, err := ledger.CreateStay(client.Context(), &prop, &owner, ledger.CreateStayInput{
		UnitTypeID: ut.ID, UnitID: new(u1.ID), RatePlanID: plan.ID,
		ArrivalDate: prop.BusinessDate, DepartureDate: prop.BusinessDate.AddDays(2), Adults: 2,
		GuestName: "Aina Guest", GuestEmail: &guestEmail,
	})
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&owner).PostJSON(fmt.Sprintf("/p/%s/stays/%d/concierge-link", prop.Code, stay.ID), map[string]any{"send_email": true}).
		AssertOK().AssertSee(fmt.Sprintf("/guest/%s/stays/%d", prop.Code, stay.ID))
	emails.AssertQueued(func(m mails.CheckInDetails, email mail.QueuedEmail) bool {
		return email.HasTo(guestEmail) && strings.Contains(m.ActionURL, fmt.Sprintf("/guest/%s/stays/%d", prop.Code, stay.ID))
	})
}

func seedCheckedInConciergeStay(t *testing.T, client *laraveltest.Client) (models.Property, models.User, models.Stay, string) {
	t.Helper()
	prop, owner, ut, u1, _, plan, _, _ := fixtures.SeedTTLockFixture(t, client, true, models.PasscodeModeGenerated, models.PasscodeTimingCheckIn)
	ctx := client.Context()

	_, _ = guestapp.SaveConciergeSettings(ctx, &prop, &owner, guestapp.ConciergeSettingsInput{
		WelcomeMessage: new("Enjoy your Kuala Lumpur stay!"),
		HouseRules:     new("No parties. Remove shoes inside."),
	})
	_, _ = guestapp.CreateWifiNetwork(ctx, &prop, &owner, guestapp.WifiNetworkInput{
		SSID: "Home-Main-WiFi", Password: new("WifiPass7788"), IsMain: true, IsActive: true,
	})
	_, _ = guestapp.CreateWifiNetwork(ctx, &prop, &owner, guestapp.WifiNetworkInput{
		SSID: "Staff-Hidden-WiFi", Password: new("HiddenSecret"), IsActive: false,
	})

	stay, err := ledger.CreateStay(ctx, &prop, &owner, ledger.CreateStayInput{
		UnitTypeID: ut.ID, UnitID: new(u1.ID), RatePlanID: plan.ID,
		ArrivalDate: prop.BusinessDate, DepartureDate: prop.BusinessDate.AddDays(2), Adults: 2,
		GuestName: "Daniel Tan",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.TransitionStayStatus(ctx, &prop, &owner, stay.ID, models.StayCheckedIn); err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.PostNightCharge(ctx, &prop, &owner, stay.ID, new(prop.BusinessDate)); err != nil {
		t.Fatal(err)
	}
	cash, _ := model.Query[models.PaymentMethodConfig]().WhereEq("property_id", prop.ID).WhereEq("type", "cash").First(ctx)
	if _, err := ledger.RecordPayment(ctx, &prop, &owner, stay.ID, ledger.RecordPaymentInput{
		PaymentMethodID: new(cash.ID), Amount: numeric.MustParse("50.00"), Purpose: models.PurposeSettlement,
	}); err != nil {
		t.Fatal(err)
	}
	signedURL, err := core.BuildGuestConciergeURL(ctx, &prop, stay.ID)
	if err != nil {
		t.Fatal(err)
	}
	return prop, owner, stay, signedURL
}

func TestConciergeGuestStayPageShowsRealDataAndHidesSecretsAfterCheckout(t *testing.T) {
	client := tests.New(t, fixtures.TtlockTestEnv())
	_ = mailtest.New(client)
	httpclienttest.New(client).PreventStrayRequests().
		Respond("ttlock.fake.test/oauth2/token", httpclienttest.JSON(map[string]any{
			"access_token": "tok_c", "refresh_token": "ref_c", "expires_in": 7776000,
		})).
		Respond("ttlock.fake.test/v3/keyboardPwd/get", httpclienttest.JSON(map[string]any{
			"keyboardPwdId": 88001, "keyboardPwd": "654912",
		})).
		Respond("ttlock.fake.test/v3/keyboardPwd/delete", httpclienttest.JSON(map[string]any{"errcode": 0}))

	prop, owner, stay, signedURL := seedCheckedInConciergeStay(t, client)
	ctx := client.Context()

	// Unsigned / tampered / expired -> 403.
	client.Get(fmt.Sprintf("/guest/%s/stays/%d", prop.Code, stay.ID)).AssertForbidden().AssertInertia("Guest/Error")
	client.Get(signedURL + "tampered").AssertForbidden().AssertInertia("Guest/Error")
	expiredURL, _ := urls.TemporarySignedRouteUntil(ctx, "guest.concierge.show", time.Now().Add(-time.Hour), "code", prop.Code, "stay", stay.ID)
	client.Get(expiredURL).AssertForbidden().AssertInertia("Guest/Error")

	// Signed link shows stay details and offers e-invoicing only for eligible closed stays.
	expectedStmt, _ := ledger.BuildFolioStatement(ctx, &prop, &stay)
	res := client.Get(signedURL).AssertOK().AssertInertia("Guest/Concierge").
		AssertProp("auth.user", nil).
		AssertProp("concierge.isActiveStay", true).
		AssertProp("concierge.doorCode.status", "active").
		AssertProp("concierge.doorCode.code", "654912").
		AssertProp("concierge.houseRules", "No parties. Remove shoes inside.").
		AssertProp("concierge.checkOutTime", "11:00").
		AssertProp("concierge.folio.balance", *expectedStmt.Balance).
		AssertPropMissing("actions.invoiceUrl")

	if !strings.Contains(res.Body, "Home-Main-WiFi") || !strings.Contains(res.Body, "WifiPass7788") {
		t.Fatalf("expected active Wi-Fi credentials on concierge page")
	}
	if strings.Contains(res.Body, "Staff-Hidden-WiFi") || strings.Contains(res.Body, "HiddenSecret") {
		t.Fatalf("inactive Wi-Fi must not be exposed on concierge page")
	}
	bodyLower := strings.ToLower(res.Body)
	for _, banned := range []string{"vendor offer", "marketplace", "ai chat"} {
		if strings.Contains(bodyLower, banned) {
			t.Fatalf("concierge page must not mention %q", banned)
		}
	}

	// Even when staff is logged in, auth.user is stripped on guest routes.
	client.ActingAs(&owner).Get(signedURL).AssertOK().AssertProp("auth.user", nil)

	// Checkout hides door code and Wi-Fi while keeping ended summary & folio balance accessible.
	if _, err := ledger.TransitionStayStatus(ctx, &prop, &owner, stay.ID, models.StayCheckedOut); err != nil {
		t.Fatal(err)
	}
	checkedOutRes := client.Get(signedURL).AssertOK().AssertInertia("Guest/Concierge").
		AssertProp("concierge.isCheckedOut", true).
		AssertProp("concierge.doorCode.status", "none")
	if strings.Contains(checkedOutRes.Body, "654912") || strings.Contains(checkedOutRes.Body, "WifiPass7788") {
		t.Fatalf("checked-out concierge page must not leak door code or Wi-Fi password")
	}
	preURL, _ := core.BuildGuestPreCheckInURL(ctx, &prop, stay.ID)
	client.Get(preURL).AssertStatus(410)
}

func TestConciergeCancelledStayErrorAndDoorCodeFailureCopyAndRateLimit(t *testing.T) {
	client := tests.New(t)
	_ = mailtest.New(client)
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	_ = ledger.SeedPropertyDefaults(client.Context(), &prop)
	_ = feature.For(&prop).Activate(client.Context(), features.DoorLocks)
	ut := client.Create(factories.UnitType.For("property", prop))
	u1 := client.Create(factories.Unit.For("property", prop).For("unit_type", ut))
	plan := client.Create(factories.RatePlan.For("property", prop).For("unit_type", ut))

	stay, err := ledger.CreateStay(client.Context(), &prop, &owner, ledger.CreateStayInput{
		UnitTypeID: ut.ID, UnitID: new(u1.ID), RatePlanID: plan.ID,
		ArrivalDate: prop.BusinessDate, DepartureDate: prop.BusinessDate.AddDays(2), Adults: 1, GuestName: "Lim Mei",
	})
	if err != nil {
		t.Fatal(err)
	}

	// Simulate failed door passcode -> guest sees specific error naming the problem and next step.
	lock := models.DoorLock{PropertyID: prop.ID, UnitID: new(u1.ID), Provider: models.LockProviderTTLock, TTLockLockID: new(int64(555)), Name: "Front Door"}
	_ = model.Create(client.Context(), &lock)
	failedPC := models.DoorPasscode{
		PropertyID: prop.ID, DoorLockID: lock.ID, StayID: new(stay.ID),
		Kind: models.PasscodeKindGenerated, Status: models.PasscodeFailed, Label: stay.Reference,
		StartsAt: time.Now(), EndsAt: time.Now().Add(time.Hour), IdempotencyKey: "fail:1",
	}
	_ = model.Create(client.Context(), &failedPC)

	link, err := core.BuildGuestConciergeURL(client.Context(), &prop, stay.ID)
	if err != nil {
		t.Fatal(err)
	}
	client.Get(link).AssertOK().
		AssertProp("concierge.doorCode.status", "failed").
		AssertSee("Your door code is not ready yet.")

	// Cancelled stay -> 410 Gone.
	if _, err := ledger.TransitionStayStatus(client.Context(), &prop, &owner, stay.ID, models.StayCancelled); err != nil {
		t.Fatal(err)
	}
	client.Get(link).AssertStatus(410).AssertInertia("Guest/Error")

	// Rate limit (30/min bucket) returns 429 after 30 hits.
	for range 30 {
		_ = client.Get(link)
	}
	client.Get(link).AssertStatus(429)
}
