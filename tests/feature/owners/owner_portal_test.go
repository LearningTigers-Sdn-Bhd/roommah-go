package owners_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/ledger"
	"app/actions/owners"
	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func createActiveOwnerWithLogin(
	t *testing.T,
	client *laraveltest.Client,
	prop models.Property,
	name, email string,
) (models.UnitOwner, models.User, models.UnitOwnerUser) {
	t.Helper()
	hashed, err := hash.Make(client.Context(), "password")
	if err != nil {
		t.Fatal(err)
	}
	now := date.Now(client.Context())
	user := models.User{
		IsUnitOwner: true, Name: name, Email: email, EmailVerifiedAt: &now,
		Password: hashed, EmailDeviceCheck: true,
	}
	if err := model.Create(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	owner := models.UnitOwner{PropertyID: prop.ID, Kind: models.OwnerKindIndividual, Name: name}
	if err := model.Create(client.Context(), &owner); err != nil {
		t.Fatal(err)
	}
	link := models.UnitOwnerUser{
		PropertyID: prop.ID, UnitOwnerID: owner.ID, UserID: user.ID,
		Status: models.OwnerLinkActive, AcceptedAt: &now,
	}
	if err := model.Create(client.Context(), &link); err != nil {
		t.Fatal(err)
	}
	return owner, user, link
}

func TestOwnerPortalAuthTwoFactorAndStaffSeparation(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	prop, manager, u1, _ := fixtures.SeedUnitOwnerWorld(t, client)
	admin := client.Create(factories.User.State(factories.Admin))
	owner, ownerUser, _ := createActiveOwnerWithLogin(t, client, prop, "Farah Owner", "farah@owner.test")
	if _, err := owners.CreateUnitOwnershipPeriod(client.Context(), &prop, &manager, owners.OwnershipPeriodInput{
		UnitID: u1.ID, StartsOn: date.Date{Year: 2026, Month: 1, Day: 1}, ManagementFeePercent: numeric.MustParse("30.00"),
		Shares: []owners.OwnershipShareInput{{UnitOwnerID: owner.ID, SharePercent: numeric.MustParse("100.00")}},
	}); err != nil {
		t.Fatal(err)
	}

	// Owner signs in with new-device email OTP (same flow as staff) and lands on /owner -> /owner/{code}.
	code := fixtures.SignInExpectingDeviceCode(t, client, emails, ownerUser)
	client.Post("/login/verify-device", url.Values{"code": {code}}).
		AssertRedirect("/owner").
		AssertOK().AssertInertia("Owner/Dashboard")

	// Owner cannot access any /p/{code} staff route.
	client.Get("/p/" + prop.Code + "/stays").AssertStatus(404)
	client.Get("/p/" + prop.Code + "/settings/unit-owners").AssertStatus(404)

	// Staff and platform admin cannot access /owner routes.
	client.ActingAs(&manager).Get("/owner").AssertStatus(404)
	client.ActingAs(&manager).Get("/owner/" + prop.Code).AssertStatus(404)
	client.ActingAs(&admin).Get("/owner").AssertStatus(404)

	// Owner can enable TOTP 2FA on /account/security and sign in with a TOTP code.
	secret, _ := fixtures.EnableAndConfirmTwoFactor(t, client, &ownerUser)
	client.Travel(31 * time.Second)
	client.ActingAs(&ownerUser).Post("/logout", nil).AssertRedirect("/login")
	client.Post("/login", url.Values{"email": {ownerUser.Email}, "password": {"password"}}).AssertRedirect("/two-factor-challenge")
	totpCode, err := totp.GenerateCode(secret, date.Now(client.Context()))
	if err != nil {
		t.Fatal(err)
	}
	client.Post("/two-factor-challenge", url.Values{"code": {totpCode}}).
		AssertRedirect("/owner").
		AssertOK().AssertInertia("Owner/Dashboard")
}

func TestOwnerPortalStrictIsolationAndZeroGuestPIILeakage(t *testing.T) {
	client := tests.New(t)
	propA, managerA, unitA1, unitA2 := fixtures.SeedUnitOwnerWorld(t, client)
	propB, managerB, unitB1, _ := fixtures.SeedUnitOwnerWorld(t, client)

	ownerA1, userA1, _ := createActiveOwnerWithLogin(t, client, propA, "Owner One", "owner1@test.my")
	ownerA2, _, _ := createActiveOwnerWithLogin(t, client, propA, "Owner Two", "owner2@test.my")
	ownerB1, _, _ := createActiveOwnerWithLogin(t, client, propB, "Owner Three", "owner3@test.my")

	for _, assign := range []struct {
		prop  models.Property
		actor models.User
		unit  models.Unit
		owner models.UnitOwner
	}{
		{propA, managerA, unitA1, ownerA1},
		{propA, managerA, unitA2, ownerA2},
		{propB, managerB, unitB1, ownerB1},
	} {
		if _, err := owners.CreateUnitOwnershipPeriod(client.Context(), &assign.prop, &assign.actor, owners.OwnershipPeriodInput{
			UnitID: assign.unit.ID, StartsOn: date.Date{Year: 2026, Month: 1, Day: 1}, ManagementFeePercent: numeric.MustParse("30.00"),
			Shares: []owners.OwnershipShareInput{{UnitOwnerID: assign.owner.ID, SharePercent: numeric.MustParse("100.00")}},
		}); err != nil {
			t.Fatal(err)
		}
	}

	// Create stays with sensitive guest PII on A1, A2, and B1.
	stayA1 := createPIIStayForUnit(t, client, propA, managerA, unitA1, "Secret Guest Name", "secret.guest@example.com", "+60198887777", "A99887766")
	stayA2 := createPIIStayForUnit(t, client, propA, managerA, unitA2, "Other Owner Guest", "other@example.com", "+60191112222", "B11223344")
	stayB1 := createPIIStayForUnit(t, client, propB, managerB, unitB1, "Prop B Guest", "propb@example.com", "+60193334444", "C55667788")

	// Owner 1 sees own unit and stay.
	dash := client.ActingAs(&userA1).Get("/owner/" + propA.Code).AssertOK().AssertInertia("Owner/Dashboard")
	staysResp := client.ActingAs(&userA1).Get("/owner/" + propA.Code + "/stays").AssertOK().AssertInertia("Owner/Stays")
	stayShow := client.ActingAs(&userA1).Get("/owner/" + propA.Code + "/stays/" + fixtures.Itoa(stayA1.ID)).AssertOK().AssertInertia("Owner/StayShow")
	client.ActingAs(&userA1).Get("/owner/" + propA.Code + "/units/" + fixtures.Itoa(unitA1.ID)).AssertOK().AssertInertia("Owner/UnitShow")
	client.ActingAs(&userA1).Get("/owner/" + propA.Code + "/calendar").AssertOK().AssertInertia("Owner/Calendar")

	assertNoPortalPIILeak(t, stayA1.Reference, dash.Body, staysResp.Body, stayShow.Body)

	// Same property and cross-property IDs must answer 404.
	for _, path := range []string{
		"/owner/" + propA.Code + "/units/" + fixtures.Itoa(unitA2.ID),
		"/owner/" + propA.Code + "/stays?unit=" + fixtures.Itoa(unitA2.ID),
		"/owner/" + propA.Code + "/stays/" + fixtures.Itoa(stayA2.ID),
		"/owner/" + propB.Code,
		"/owner/" + propA.Code + "/units/" + fixtures.Itoa(unitB1.ID),
		"/owner/" + propA.Code + "/stays/" + fixtures.Itoa(stayB1.ID),
	} {
		client.ActingAs(&userA1).Get(path).AssertStatus(404)
	}

	// Amounts hidden by default, shown when property setting turned on.
	if strings.Contains(stayShow.Body, `"totalAmount":"`) {
		t.Fatalf("expected amounts hidden when unit_owner_show_amounts is off")
	}
	if _, err := db.Exec(client.Context(), "update property_settings set unit_owner_show_amounts = true where property_id = ?", propA.ID); err != nil {
		t.Fatal(err)
	}
	stayWithAmt := client.ActingAs(&userA1).Get("/owner/" + propA.Code + "/stays/" + fixtures.Itoa(stayA1.ID)).AssertOK()
	if !strings.Contains(stayWithAmt.Body, `"totalAmount":"400.00"`) {
		t.Fatalf("expected totalAmount 400.00 when amounts visible, got %s", stayWithAmt.Body)
	}
}

func assertNoPortalPIILeak(t *testing.T, stayRef string, bodies ...string) {
	t.Helper()
	forbidden := []string{
		"Secret Guest Name", "secret.guest@example.com", "+60198887777", "A99887766",
		stayRef, "Owner Two", "A-102", "Other Owner Guest", "Prop B Guest",
	}
	for _, body := range bodies {
		for _, val := range forbidden {
			if strings.Contains(body, val) {
				t.Fatalf("owner portal leaked forbidden value %q", val)
			}
		}
	}
}

func TestOwnerPortalInvitationsBankEditAndRevocation(t *testing.T) {
	client := tests.New(t)
	propA, _, _, _ := fixtures.SeedUnitOwnerWorld(t, client)
	propB, _, _, _ := fixtures.SeedUnitOwnerWorld(t, client)

	ownerA, user1, _ := createActiveOwnerWithLogin(t, client, propA, "Owner A", "multi@owner.test")
	_, user2, _ := createActiveOwnerWithLogin(t, client, propA, "Stranger", "stranger@owner.test")
	ownerB := models.UnitOwner{PropertyID: propB.ID, Kind: models.OwnerKindIndividual, Name: "Owner B"}
	if err := model.Create(client.Context(), &ownerB); err != nil {
		t.Fatal(err)
	}
	pendingLink := models.UnitOwnerUser{
		PropertyID: propB.ID, UnitOwnerID: ownerB.ID, UserID: user1.ID, Status: models.OwnerLinkPending,
	}
	if err := model.Create(client.Context(), &pendingLink); err != nil {
		t.Fatal(err)
	}

	// Pending link cannot open /owner/{codeB} until accepted; stranger cannot accept user1's link.
	client.ActingAs(&user1).Get("/owner/" + propB.Code).AssertStatus(404)
	client.ActingAs(&user2).Post("/owner/links/"+fixtures.Itoa(pendingLink.ID)+"/accept", nil).AssertStatus(404)
	client.ActingAs(&user1).Post("/owner/links/"+fixtures.Itoa(pendingLink.ID)+"/accept", nil).AssertRedirect("/owner")
	client.ActingAs(&user1).Get("/owner/" + propB.Code).AssertOK().AssertInertia("Owner/Dashboard")

	// Owner edits own bank details, logged as by=owner.
	client.ActingAs(&user1).Put("/owner/"+propA.Code+"/bank", url.Values{
		"bank_name": {"CIMB"}, "account_name": {"Owner A"}, "account_number": {"8001 2233 4455"},
	}).AssertRedirect("/owner/" + propA.Code + "/bank")
	client.AssertDatabaseHas("unit_owner_bank_accounts", db.Values{"unit_owner_id": ownerA.ID, "bank_name": "CIMB", "account_number_last4": "4455"})
	client.AssertDatabaseHas("activity_logs", db.Values{"event": "unit_owner.bank_account_changed", "subject_id": ownerA.ID})

	// Revoking link immediately cuts off portal access with 404.
	if _, err := db.Exec(client.Context(), "update unit_owner_users set status = 'revoked', revoked_at = now() where property_id = ? and user_id = ?", propB.ID, user1.ID); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&user1).Get("/owner/" + propB.Code).AssertStatus(404)
}

func createPIIStayForUnit(
	t *testing.T,
	client *laraveltest.Client,
	prop models.Property,
	actor models.User,
	unit models.Unit,
	guestName, email, phone, passport string,
) models.Stay {
	t.Helper()
	ut, err := model.Find[models.UnitType](client.Context(), unit.UnitTypeID)
	if err != nil {
		t.Fatal(err)
	}
	plan := client.Create(factories.RatePlan.For("property", prop).For("unit_type", ut))
	if _, err := db.Exec(client.Context(), "update rate_plans set nightly_rate = 200.00 where id = ?", plan.ID); err != nil {
		t.Fatal(err)
	}
	stay, err := ledger.CreateStay(client.Context(), &prop, &actor, ledger.CreateStayInput{
		UnitTypeID: unit.UnitTypeID, UnitID: new(unit.ID), RatePlanID: plan.ID,
		ArrivalDate: prop.BusinessDate, DepartureDate: prop.BusinessDate.AddDays(2), Adults: 2,
		GuestName: guestName, GuestEmail: &email, GuestPhone: &phone,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.AddIdentityDocument(client.Context(), &prop, &actor, stay.GuestID, ledger.IdentityDocumentInput{
		DocType: models.DocPassport, Number: passport,
	}); err != nil {
		t.Fatal(err)
	}
	return stay
}
