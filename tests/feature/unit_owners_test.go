package feature_test

import (
	"encoding/json"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions"
	"app/actions/core"
	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

func seedUnitOwnerWorld(t *testing.T, client *laraveltest.Client) (models.Property, models.User, models.Unit, models.Unit) {
	t.Helper()
	prop := client.Create(factories.Property)
	if _, err := core.EnsurePropertySettings(client.Context(), prop.ID); err != nil {
		t.Fatal(err)
	}
	manager := createStaffWithRole(t, client, prop, models.RoleManager)
	ut := client.Create(factories.UnitType.For("property", prop))
	u1 := client.Create(factories.Unit.For("property", prop).For("unit_type", ut).State(func(_ *factory.Faker, u *models.Unit) { u.Name = "A-101" }))
	u2 := client.Create(factories.Unit.For("property", prop).For("unit_type", ut).State(func(_ *factory.Faker, u *models.Unit) { u.Name = "A-102" }))
	return prop, manager, u1, u2
}

func TestUnitOwnersPermissionsAndCrossPropertyIsolation(t *testing.T) {
	client := tests.New(t)
	propA, managerA, unitA, _ := seedUnitOwnerWorld(t, client)
	propB, managerB, unitB, _ := seedUnitOwnerWorld(t, client)
	opsA := createStaffWithRole(t, client, propA, models.RoleOperations)
	financeA := createStaffWithRole(t, client, propA, models.RoleFinance)

	resB, err := actions.CreateUnitOwner(client.Context(), &propB, &managerB, actions.UnitOwnerInput{
		Kind: models.OwnerKindIndividual, Name: "Prop B Owner",
	}, "/owner", "/login")
	if err != nil {
		t.Fatal(err)
	}
	periodB, err := actions.CreateUnitOwnershipPeriod(client.Context(), &propB, &managerB, actions.OwnershipPeriodInput{
		UnitID: unitB.ID, StartsOn: date.Date{Year: 2026, Month: 1, Day: 1}, ManagementFeePercent: numeric.MustParse("30.00"),
		Shares: []actions.OwnershipShareInput{{UnitOwnerID: resB.Owner.ID, SharePercent: numeric.MustParse("100.00")}},
	})
	if err != nil {
		t.Fatal(err)
	}

	baseA := "/p/" + propA.Code + "/settings/unit-owners"
	client.ActingAs(&opsA).Get(baseA).AssertStatus(403)
	client.ActingAs(&opsA).Get(baseA + "/configuration").AssertStatus(403)
	client.ActingAs(&opsA).Post(baseA, url.Values{"kind": {"individual"}, "name": {"Blocked"}}).AssertStatus(403)

	client.ActingAs(&financeA).Get(baseA).AssertOK().AssertInertia("Settings/UnitOwners")
	client.ActingAs(&financeA).Post(baseA, url.Values{"kind": {"individual"}, "name": {"Blocked"}}).AssertStatus(403)
	client.ActingAs(&financeA).Put(baseA+"/configuration", url.Values{"owner_revenue_base": {"before_ota"}, "owner_default_management_fee_percent": {"30.00"}}).AssertStatus(403)

	// Cross-property IDs must answer 404.
	client.ActingAs(&managerA).Put(baseA+"/"+itoa(resB.Owner.ID), url.Values{"kind": {"individual"}, "name": {"Hijack"}}).AssertStatus(404)
	client.ActingAs(&managerA).Delete(baseA + "/" + itoa(resB.Owner.ID)).AssertStatus(404)
	client.ActingAs(&managerA).Put(baseA+"/"+itoa(resB.Owner.ID)+"/bank", url.Values{
		"bank_name": {"Maybank"}, "account_name": {"X"}, "account_number": {"12345678"},
	}).AssertStatus(404)
	client.ActingAs(&managerA).Post(baseA+"/"+itoa(resB.Owner.ID)+"/bank/reveal", nil).AssertStatus(404)
	client.ActingAs(&managerA).Post("/p/"+propA.Code+"/settings/unit-ownerships/"+itoa(periodB.ID)+"/end", url.Values{"ends_on": {"2026-12-31"}}).AssertStatus(404)
	_ = unitA
}

func TestUnitOwnershipSharesMustTotal100AndNoOverlaps(t *testing.T) {
	client := tests.New(t)
	prop, manager, u1, _ := seedUnitOwnerWorld(t, client)

	o1, err := actions.CreateUnitOwner(client.Context(), &prop, &manager, actions.UnitOwnerInput{Kind: models.OwnerKindIndividual, Name: "Alice"}, "/owner", "/login")
	if err != nil {
		t.Fatal(err)
	}
	o2, err := actions.CreateUnitOwner(client.Context(), &prop, &manager, actions.UnitOwnerInput{Kind: models.OwnerKindIndividual, Name: "Bob"}, "/owner", "/login")
	if err != nil {
		t.Fatal(err)
	}
	o3, err := actions.CreateUnitOwner(client.Context(), &prop, &manager, actions.UnitOwnerInput{Kind: models.OwnerKindIndividual, Name: "Cara"}, "/owner", "/login")
	if err != nil {
		t.Fatal(err)
	}

	urlPeriods := "/p/" + prop.Code + "/settings/unit-ownerships"
	// 70% alone must be refused.
	client.ActingAs(&manager).PostJSON(urlPeriods, map[string]any{
		"unit_id": u1.ID, "starts_on": "2026-01-01", "management_fee_percent": "30.00",
		"shares": []map[string]any{{"unit_owner_id": o1.Owner.ID, "share_percent": "70.00"}},
	}).AssertStatus(422)

	// 60% + 30% = 90% must be refused.
	client.ActingAs(&manager).PostJSON(urlPeriods, map[string]any{
		"unit_id": u1.ID, "starts_on": "2026-01-01", "management_fee_percent": "30.00",
		"shares": []map[string]any{
			{"unit_owner_id": o1.Owner.ID, "share_percent": "60.00"},
			{"unit_owner_id": o2.Owner.ID, "share_percent": "30.00"},
		},
	}).AssertStatus(422)
	client.AssertDatabaseCount("unit_ownership_periods", 0)

	// 60% + 40% = 100% succeeds.
	client.ActingAs(&manager).PostJSON(urlPeriods, map[string]any{
		"unit_id": u1.ID, "starts_on": "2026-01-01", "management_fee_percent": "30.00",
		"shares": []map[string]any{
			{"unit_owner_id": o1.Owner.ID, "share_percent": "60.00"},
			{"unit_owner_id": o2.Owner.ID, "share_percent": "40.00"},
		},
	}).AssertRedirect("/p/" + prop.Code + "/settings/unit-owners")

	period1, err := model.Query[models.UnitOwnershipPeriod]().WhereEq("unit_id", u1.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Overlapping period on same unit is refused.
	client.ActingAs(&manager).PostJSON(urlPeriods, map[string]any{
		"unit_id": u1.ID, "starts_on": "2026-06-01", "management_fee_percent": "25.00",
		"shares": []map[string]any{{"unit_owner_id": o3.Owner.ID, "share_percent": "100.00"}},
	}).AssertStatus(422)

	// Archive refused while owner has active ownership.
	client.ActingAs(&manager).Delete("/p/" + prop.Code + "/settings/unit-owners/" + itoa(o1.Owner.ID)).AssertInvalid("owner")

	// End period on 2026-05-14, then hand over to 3 co-owners totaling 100% on 2026-05-15.
	client.ActingAs(&manager).Post(urlPeriods+"/"+itoa(period1.ID)+"/end", url.Values{"ends_on": {"2026-05-14"}}).AssertRedirect("/p/" + prop.Code + "/settings/unit-owners")
	client.ActingAs(&manager).PostJSON(urlPeriods, map[string]any{
		"unit_id": u1.ID, "starts_on": "2026-05-15", "management_fee_percent": "25.00",
		"shares": []map[string]any{
			{"unit_owner_id": o1.Owner.ID, "share_percent": "33.34"},
			{"unit_owner_id": o2.Owner.ID, "share_percent": "33.33"},
			{"unit_owner_id": o3.Owner.ID, "share_percent": "33.33"},
		},
	}).AssertRedirect("/p/" + prop.Code + "/settings/unit-owners")
	client.AssertDatabaseCount("unit_ownership_periods", 2)
}

func TestUnitOwnerPortalLoginLifecycleAndRefusals(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	propA, managerA, _, _ := seedUnitOwnerWorld(t, client)
	propB, managerB, _, _ := seedUnitOwnerWorld(t, client)

	baseA := "/p/" + propA.Code + "/settings/unit-owners"
	client.ActingAs(&managerA).Post(baseA, url.Values{
		"kind": {"individual"}, "name": {"Aisha Rahman"}, "login_email": {"aisha@owner.test"},
	}).AssertRedirect(baseA)

	emails.AssertSent(func(m mails.OwnerPortalWelcome, msg *mail.Email) bool {
		return msg.HasTo("aisha@owner.test")
	})

	ownerUser, err := model.Query[models.User]().WhereEq("email", "aisha@owner.test").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !ownerUser.IsUnitOwner || ownerUser.PropertyID != nil {
		t.Fatalf("expected separate is_unit_owner user with nil PropertyID, got %+v", ownerUser)
	}
	client.AssertDatabaseMissing("property_memberships", db.Values{"user_id": ownerUser.ID})

	// Staff email refused when setting owner login.
	client.ActingAs(&managerA).Post(baseA, url.Values{
		"kind": {"individual"}, "name": {"Bad Login"}, "login_email": {managerA.Email},
	}).AssertInvalid("login_email")

	// Existing owner login invited on Property B -> pending link + invitation mail + 5-min resend cooldown.
	client.ActingAs(&managerB).Post("/p/"+propB.Code+"/settings/unit-owners", url.Values{
		"kind": {"company"}, "name": {"Aisha Holdings"}, "login_email": {"aisha@owner.test"},
	}).AssertRedirect("/p/" + propB.Code + "/settings/unit-owners")

	emails.AssertSent(func(m mails.OwnerPortalLinkInvitation, msg *mail.Email) bool {
		return msg.HasTo("aisha@owner.test") && m.PropertyName == propB.Name
	})

	ownerB, err := model.Query[models.UnitOwner]().WhereEq("property_id", propB.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&managerB).Post("/p/"+propB.Code+"/settings/unit-owners/"+itoa(ownerB.ID)+"/login/resend", nil).AssertInvalid("login_email")
	client.Travel(6 * time.Minute)
	client.ActingAs(&managerB).Post("/p/"+propB.Code+"/settings/unit-owners/"+itoa(ownerB.ID)+"/login/resend", nil).AssertRedirect("/p/" + propB.Code + "/settings/unit-owners")

	ownerA, err := model.Query[models.UnitOwner]().WhereEq("property_id", propA.ID).WhereEq("name", "Aisha Rahman").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&managerA).Post(baseA+"/"+itoa(ownerA.ID)+"/login/reset", nil).AssertInvalid("login_email")
}

func TestUnitOwnerBankAccountEncryptionMaskingAndRevealAudit(t *testing.T) {
	client := tests.New(t)
	propA, managerA, _, _ := seedUnitOwnerWorld(t, client)

	// Custom role with unit-owners.manage ONLY (no owner-statements.manage finance permission).
	noFinanceRole := models.Role{PropertyID: propA.ID, Name: "Owner Admin"}
	if err := model.Create(client.Context(), &noFinanceRole); err != nil {
		t.Fatal(err)
	}
	for _, perm := range []models.Permission{models.PermUnitOwnersView, models.PermUnitOwnersManage} {
		if _, err := db.Exec(client.Context(), "insert into role_permissions (role_id, permission) values (?, ?)", noFinanceRole.ID, string(perm)); err != nil {
			t.Fatal(err)
		}
	}
	nonFinance := client.Create(factories.User.State(factories.ForProperty(propA)))
	attachMembership(t, client, propA, nonFinance, noFinanceRole)
	finance := createStaffWithRole(t, client, propA, models.RoleFinance)

	res, err := actions.CreateUnitOwner(client.Context(), &propA, &managerA, actions.UnitOwnerInput{Kind: models.OwnerKindIndividual, Name: "Aisha Rahman"}, "/owner", "/login")
	if err != nil {
		t.Fatal(err)
	}
	baseA := "/p/" + propA.Code + "/settings/unit-owners"
	bankForm := url.Values{
		"bank_name": {"Maybank"}, "account_name": {"Aisha Rahman"}, "account_number": {"5123 4567 8901"}, "swift_code": {"maybmykl"},
	}
	// Owner admins without the finance permission cannot redirect payouts to another account.
	client.ActingAs(&nonFinance).Put(baseA+"/"+itoa(res.Owner.ID)+"/bank", bankForm).AssertStatus(403)
	client.AssertDatabaseCount("unit_owner_bank_accounts", 0)
	client.ActingAs(&managerA).Put(baseA+"/"+itoa(res.Owner.ID)+"/bank", bankForm).AssertRedirect(baseA)

	acct, err := model.Query[models.UnitOwnerBankAccount]().WhereEq("unit_owner_id", res.Owner.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(acct.AccountNumberEncrypted, "5123") || acct.AccountNumberLast4 != "8901" || acct.SwiftCode == nil || *acct.SwiftCode != "MAYBMYKL" {
		t.Fatalf("unexpected encrypted bank account: %+v", acct)
	}

	resp := client.ActingAs(&nonFinance).Get(baseA).AssertOK()
	if strings.Contains(resp.Body, "5123 4567 8901") || !strings.Contains(resp.Body, "••••8901") {
		t.Fatalf("expected masked bank account ••••8901 and no plaintext in page response")
	}
	client.ActingAs(&nonFinance).Post(baseA+"/"+itoa(res.Owner.ID)+"/bank/reveal", nil).AssertStatus(403)

	rev := client.ActingAs(&finance).Post(baseA+"/"+itoa(res.Owner.ID)+"/bank/reveal", nil).AssertOK()
	var payload map[string]string
	if err := json.Unmarshal([]byte(rev.Body), &payload); err != nil || payload["account_number"] != "5123 4567 8901" {
		t.Fatalf("expected revealed account number, got %q err=%v", rev.Body, err)
	}

	revealLog, err := model.Query[models.ActivityLog]().
		WhereEq("property_id", propA.ID).WhereEq("event", "unit_owner.bank_account_revealed").First(client.Context())
	if err != nil || revealLog.CauserID == nil || *revealLog.CauserID != finance.ID {
		t.Fatalf("expected reveal activity log for finance actor, got %+v err=%v", revealLog, err)
	}
	if revealLog.Properties != nil {
		if raw, _ := json.Marshal(revealLog.Properties.V); strings.Contains(string(raw), "5123") {
			t.Fatalf("reveal activity log must never store plaintext account number: %s", string(raw))
		}
	}
}
