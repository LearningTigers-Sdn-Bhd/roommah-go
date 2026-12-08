package cityledger_test

import (
	"fmt"
	"net/http"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/access"
	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func companiesBase(prop models.Property) string {
	return "/p/" + prop.Code + "/finance/city-ledger/companies"
}

func TestCompanyEnumsAndPermissions(t *testing.T) {
	opts := models.CompanyTypeOptions()
	if len(opts) != 3 || opts[0].Value != "corporate" || opts[1].Value != "travel_agent" || opts[2].Value != "government" {
		t.Fatalf("unexpected company type options: %+v", opts)
	}
	if !models.CompanyActive.CanTransitionTo(models.CompanySuspended) || models.CompanyActive.CanTransitionTo(models.CompanyActive) {
		t.Fatal("unexpected company status transitions")
	}

	cases := []struct {
		role        models.DefaultRole
		listStatus  int
		canManage   *bool
		storeStatus int
	}{
		{models.RoleOwner, http.StatusOK, new(true), http.StatusFound},
		{models.RoleManager, http.StatusOK, new(true), http.StatusFound},
		{models.RoleFinance, http.StatusOK, new(true), http.StatusFound},
		{models.RoleOperations, http.StatusOK, new(false), http.StatusForbidden},
		{models.RoleCleaning, http.StatusForbidden, nil, http.StatusForbidden},
	}

	for _, tc := range cases {
		t.Run(string(tc.role), func(t *testing.T) {
			client := tests.New(t)
			prop := client.Create(factories.Property)
			user := fixtures.CreateStaffWithRole(t, client, prop, tc.role)
			url := companiesBase(prop)

			resp := client.ActingAs(&user).Get(url).AssertStatus(tc.listStatus)
			if tc.canManage != nil {
				resp.AssertInertia("Finance/CityLedger/Companies/Index").AssertProp("canManage", *tc.canManage)
			}
			client.ActingAs(&user).WithoutRedirects().PostJSON(url, map[string]any{"name": "JKR Sabah", "type": "government"}).
				AssertStatus(tc.storeStatus)
		})
	}
}

func TestCompanyListAndTenantIsolation(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	ops := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOperations)
	owner := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOwner)
	otherProp := client.Create(factories.Property)

	client.Create(factories.Company.For("property", prop), func(c *models.Company) { c.Name = "petronas Miri" })
	limit := numeric.MustParse("5000.00")
	client.Create(factories.Company.For("property", prop), func(c *models.Company) {
		c.Name = "Borneo Travel"
		c.Type = models.CompanyTravelAgent
		c.Status = models.CompanySuspended
		c.CreditLimit = &limit
	})
	foreign := client.Create(factories.Company.For("property", otherProp), func(c *models.Company) { c.Name = "Another property" })

	client.ActingAs(&ops).Get(companiesBase(prop)).
		AssertOK().
		AssertInertia("Finance/CityLedger/Companies/Index").
		AssertProp("canManage", false).
		AssertProp("companies.0.name", "Borneo Travel").
		AssertProp("companies.0.typeLabel", "Travel agent").
		AssertProp("companies.0.creditLimit", "5000.00").
		AssertProp("companies.0.status.value", "suspended").
		AssertProp("companies.1.name", "petronas Miri")

	client.ActingAs(&owner).Get(fmt.Sprintf("%s/%d", companiesBase(prop), foreign.ID)).AssertNotFound()
	client.ActingAs(&owner).PostJSON(fmt.Sprintf("%s/%d/suspend", companiesBase(prop), foreign.ID), nil).AssertNotFound()
}

func TestCreateCompanyAndValidation(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	finance := fixtures.CreateStaffWithRole(t, client, prop, models.RoleFinance)
	otherProp := client.Create(factories.Property)
	client.Create(factories.Company.For("property", otherProp), func(c *models.Company) { c.Name = "Borneo Travel" })

	payload := map[string]any{
		"name": "Borneo Travel", "type": "travel_agent", "market": "international",
		"brn": "202001012345", "billing_city": "Sandakan",
		"contact_email": " Accounts@BorneoTravel.my ", "contact_phone": "012-345 6789",
		"credit_limit": "20000.00", "payment_terms_days": 30, "direct_bill_enabled": true,
	}
	resp := client.ActingAs(&finance).PostJSON(companiesBase(prop), payload)
	company, err := model.Query[models.Company]().WhereEq("property_id", prop.ID).WhereEq("name", "Borneo Travel").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	resp.AssertRedirect(fmt.Sprintf("%s/%d", companiesBase(prop), company.ID))
	if company.Type != models.CompanyTravelAgent || company.Status != models.CompanyActive ||
		company.ContactEmail == nil || *company.ContactEmail != "accounts@borneotravel.my" ||
		company.ContactPhone == nil || *company.ContactPhone != "+60123456789" ||
		company.BRN != nil || company.BillingCity != nil ||
		company.CreditLimit == nil || company.CreditLimit.String() != "20000.00" ||
		company.PaymentTermsDays == nil || *company.PaymentTermsDays != 30 || !company.DirectBillEnabled {
		t.Fatalf("unexpected company record: %+v", company)
	}
	client.AssertDatabaseHas("activity_logs", db.Values{"property_id": prop.ID, "event": "company.created", "subject_id": company.ID})

	client.ActingAs(&finance).WithoutRedirects().PostJSON(companiesBase(prop), map[string]any{
		"name": "JKR Sabah", "type": "government", "contact_email": "", "contact_phone": "",
	}).AssertStatus(http.StatusFound)
	jkr, err := model.Query[models.Company]().WhereEq("property_id", prop.ID).WhereEq("name", "JKR Sabah").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if jkr.ContactEmail != nil || jkr.CreditLimit != nil || jkr.PaymentTermsDays != nil || jkr.DirectBillEnabled {
		t.Fatalf("minimal company should leave optional fields unset: %+v", jkr)
	}

	invalid := []struct {
		name  string
		body  map[string]any
		field string
	}{
		{"blank name", map[string]any{"name": "   ", "type": "corporate"}, "name"},
		{"duplicate case-insensitive", map[string]any{"name": "BORNEO TRAVEL", "type": "corporate"}, "name"},
		{"unknown type", map[string]any{"name": "X", "type": "agency"}, "type"},
		{"bad phone", map[string]any{"name": "X", "type": "corporate", "contact_phone": "12"}, "contact_phone"},
		{"bad email", map[string]any{"name": "X", "type": "corporate", "contact_email": "not-an-email"}, "contact_email"},
		{"negative credit limit", map[string]any{"name": "X", "type": "corporate", "credit_limit": "-1"}, "credit_limit"},
		{"three decimals limit", map[string]any{"name": "X", "type": "corporate", "credit_limit": "10.123"}, "credit_limit"},
		{"terms over 365", map[string]any{"name": "X", "type": "corporate", "payment_terms_days": 366}, "payment_terms_days"},
	}
	for _, tc := range invalid {
		client.ActingAs(&finance).PostJSON(companiesBase(prop), tc.body).AssertInvalid(tc.field)
	}
}

func TestUpdateCompanyDetailsAndBilling(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	finance := fixtures.CreateStaffWithRole(t, client, prop, models.RoleFinance)
	ops := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOperations)
	terms := 30
	company := client.Create(factories.Company.For("property", prop), func(c *models.Company) {
		c.Name = "Borneo Travel"
		c.PaymentTermsDays = &terms
		c.BRN = new("202001012345")
		c.BillingCity = new("Kota Kinabalu")
	})
	base := fmt.Sprintf("%s/%d", companiesBase(prop), company.ID)

	client.ActingAs(&finance).PutJSON(base+"/details", map[string]any{
		"name": "borneo travel", "type": "travel_agent", "contact_email": "", "payment_terms_days": 45, "brn": "IGNORED",
	}).AssertRedirect(base)
	updated, _ := access.FindCompany(client.Context(), prop.ID, company.ID)
	if updated.Name != "borneo travel" || updated.PaymentTermsDays == nil || *updated.PaymentTermsDays != 30 ||
		updated.BRN == nil || *updated.BRN != "202001012345" {
		t.Fatalf("details save touched unexpected fields: %+v", updated)
	}
	countBefore, _ := db.SelectOne[int](client.Context(), "select count(*) from activity_logs where property_id = ? and event = 'company.updated'", prop.ID)
	client.ActingAs(&finance).PutJSON(base+"/details", map[string]any{"name": "borneo travel", "type": "travel_agent"}).AssertRedirect(base)
	countAfter, _ := db.SelectOne[int](client.Context(), "select count(*) from activity_logs where property_id = ? and event = 'company.updated'", prop.ID)
	if countBefore != 1 || countAfter != 1 {
		t.Fatalf("expected 1 company.updated log (no-op should log nothing), got %d -> %d", countBefore, countAfter)
	}

	client.ActingAs(&finance).PutJSON(base+"/billing", map[string]any{
		"brn": "202001012345", "tin": "", "billing_address_line1": "Lot 5, Jalan Pantai",
		"billing_postal_code": "88000", "billing_city": "Kota Kinabalu",
		"billing_state_code": "Sabah", "billing_country_code": "MY", "name": "Ignored",
	}).AssertRedirect(base)
	client.ActingAs(&finance).Get(base).AssertInertia("Finance/CityLedger/Companies/Show").
		AssertProp("tab", "details").
		AssertProp("company.billingCountryCode", "MY").
		AssertProp("company.billingAddress", "Lot 5, Jalan Pantai\n88000 Kota Kinabalu\nSabah, Malaysia")

	client.ActingAs(&finance).PutJSON(base+"/billing", map[string]any{"billing_country_code": "XX"}).AssertInvalid("billing_country_code")
	client.ActingAs(&ops).PutJSON(base+"/billing", map[string]any{"brn": "X"}).AssertForbidden()

	_, _ = db.Exec(client.Context(), "update companies set profile_managed_by_company = true where id = ?", company.ID)
	client.ActingAs(&finance).PutJSON(base+"/billing", map[string]any{"brn": "CHANGED"}).AssertRedirect(base)
	locked, _ := access.FindCompany(client.Context(), prop.ID, company.ID)
	if locked.BRN == nil || *locked.BRN != "202001012345" {
		t.Fatalf("billing should not change when profile_managed_by_company is true: %+v", locked)
	}
}

func TestUpdateCompanyCreditAndStatus(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	manager := fixtures.CreateStaffWithRole(t, client, prop, models.RoleManager)
	ops := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOperations)
	limit := numeric.MustParse("100.00")
	company := client.Create(factories.Company.For("property", prop), func(c *models.Company) {
		c.Name = "Borneo Travel"
		c.CreditLimit = &limit
		c.DirectBillEnabled = true
	})
	base := fmt.Sprintf("%s/%d", companiesBase(prop), company.ID)

	client.ActingAs(&ops).Get(base+"/credit").AssertOK().
		AssertInertia("Finance/CityLedger/Companies/Show").
		AssertProp("tab", "credit").
		AssertProp("canManage", false)
	client.ActingAs(&ops).PutJSON(base+"/credit", map[string]any{"direct_bill_enabled": false}).AssertForbidden()

	client.ActingAs(&manager).PutJSON(base+"/credit", map[string]any{"credit_limit": "-1"}).AssertInvalid("credit_limit")
	client.ActingAs(&manager).PutJSON(base+"/credit", map[string]any{"credit_limit": "10.123"}).AssertInvalid("credit_limit")
	client.ActingAs(&manager).PutJSON(base+"/credit", map[string]any{"payment_terms_days": 366}).AssertInvalid("payment_terms_days")

	client.ActingAs(&manager).PutJSON(base+"/credit", map[string]any{
		"direct_bill_enabled": false, "pays_collected_taxes": true,
		"credit_limit": "", "payment_terms_days": 45,
		"payment_schedule_enabled": true, "agent_deposit_hours": 24,
	}).AssertRedirect(base + "/credit")
	saved, _ := access.FindCompany(client.Context(), prop.ID, company.ID)
	if saved.DirectBillEnabled || !saved.PaysCollectedTaxes || saved.CreditLimit != nil ||
		saved.PaymentTermsDays == nil || *saved.PaymentTermsDays != 45 ||
		saved.AgentDepositHours == nil || *saved.AgentDepositHours != 24 {
		t.Fatalf("unexpected credit settings: %+v", saved)
	}

	client.ActingAs(&manager).PostJSON(base+"/suspend", nil).AssertRedirect(base)
	suspended, _ := access.FindCompany(client.Context(), prop.ID, company.ID)
	if suspended.Status != models.CompanySuspended {
		t.Fatal("expected company suspended")
	}
	client.ActingAs(&manager).PostJSON(base+"/suspend", nil).AssertRedirect(base)
	client.ActingAs(&manager).PostJSON(base+"/reactivate", nil).AssertRedirect(base)
	active, _ := access.FindCompany(client.Context(), prop.ID, company.ID)
	if active.Status != models.CompanyActive {
		t.Fatal("expected company active again")
	}
	client.ActingAs(&manager).PostJSON(base+"/reactivate", nil).AssertRedirect(base)
	client.AssertDatabaseCount("activity_logs", 3) // credit update + 1 suspend + 1 reactivate
}

func TestEnableCityLedger(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOwner)
	if err := access.SeedCatalogues(client.Context(), &prop); err != nil {
		t.Fatal(err)
	}

	enabled, err := access.EnableCityLedger(client.Context(), &prop, &owner)
	if err != nil || !enabled {
		t.Fatalf("expected EnableCityLedger to activate method, got enabled=%v err=%v", enabled, err)
	}
	again, err := access.EnableCityLedger(client.Context(), &prop, &owner)
	if err != nil || again {
		t.Fatalf("expected second EnableCityLedger to return false, got again=%v err=%v", again, err)
	}
}
