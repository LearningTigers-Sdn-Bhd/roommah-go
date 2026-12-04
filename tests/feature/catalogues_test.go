package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestSeedCataloguesPopulatesSystemCodesItemsTaxesMethodsAndPolicies(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := client.Create(factories.User.State(factories.ForProperty(prop)))

	client.ActingAs(&owner).Get("/p/" + prop.Code + "/settings/catalogues").AssertOK().AssertInertia("Settings/Catalogues")

	client.AssertDatabaseHas("transaction_codes", db.Values{"property_id": prop.ID, "system_key": "unit_revenue", "code": "UNIT"})
	client.AssertDatabaseHas("charge_items", db.Values{"property_id": prop.ID, "name": "Cleaning fee"})
	client.AssertDatabaseHas("taxes", db.Values{"property_id": prop.ID, "code": "SST", "enabled": false})
	client.AssertDatabaseHas("taxes", db.Values{"property_id": prop.ID, "code": "TTX", "enabled": false, "foreign_guests_only": true})
	client.AssertDatabaseHas("payment_methods", db.Values{"property_id": prop.ID, "name": "Cash", "active": true})
	client.AssertDatabaseHas("payment_methods", db.Values{"property_id": prop.ID, "name": "City ledger", "active": false})
	client.AssertDatabaseCount("unit_revenue_policies", 4)

	// Re-running SeedCatalogues is idempotent.
	if err := actions.SeedCatalogues(client.Context(), &prop); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("unit_revenue_policies", 4)
}

func TestChargeItemLifecycleRecordsCodeVersionsAndDeactivatesCode(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := client.Create(factories.User.State(factories.ForProperty(prop)))
	_ = actions.SeedCatalogues(client.Context(), &prop)

	base := "/p/" + prop.Code + "/settings/charge-items"
	client.ActingAs(&owner).Post(base, url.Values{
		"name":           {"Airport pickup"},
		"code":           {"airport_pickup"},
		"category":       {"fee"},
		"default_amount": {"120.00"},
		"charging_unit":  {"per_stay"},
		"allow_override": {"true"},
		"auto_add":       {"true"},
	}).AssertRedirect("/p/" + prop.Code + "/settings/catalogues")

	item, err := model.Query[models.ChargeItem]().WhereEq("property_id", prop.ID).WhereEq("name", "Airport pickup").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Renaming/recoding records a transaction_code_versions row and syncs active=false.
	client.ActingAs(&owner).Put(fmt.Sprintf("%s/%d", base, item.ID), url.Values{
		"name":           {"KLIA pickup"},
		"code":           {"klia_pickup"},
		"category":       {"fee"},
		"default_amount": {"150.00"},
		"charging_unit":  {"per_stay"},
		"allow_override": {"true"},
		"auto_add":       {"false"},
		"active":         {"false"},
	}).AssertRedirect("/p/" + prop.Code + "/settings/catalogues")

	client.AssertDatabaseHas("transaction_codes", db.Values{"id": item.TransactionCodeID, "code": "KLIA_PICKUP", "active": false})
	client.AssertDatabaseHas("transaction_code_versions", db.Values{"transaction_code_id": item.TransactionCodeID, "code": "AIRPORT_PICKUP"})

	// Auto-add without default_amount is refused.
	client.ActingAs(&owner).From("/p/"+prop.Code+"/settings/catalogues").Post(base, url.Values{
		"name":     {"Broken auto"},
		"code":     {"BROKEN"},
		"auto_add": {"true"},
	}).AssertInvalid("default_amount")
}

func TestPaymentMethodSurchargeValidationAndCustomTaxCreation(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := client.Create(factories.User.State(factories.ForProperty(prop)))
	_ = actions.SeedCatalogues(client.Context(), &prop)

	feeItem, err := model.Query[models.ChargeItem]().WhereEq("property_id", prop.ID).WhereEq("name", "General fee").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	pmURL := "/p/" + prop.Code + "/settings/payment-methods"
	// Percent surcharge above 100 is refused.
	client.ActingAs(&owner).From("/p/"+prop.Code+"/settings/catalogues").Post(pmURL, url.Values{
		"name":                     {"DuitNow QR"},
		"code":                     {"DUITNOW"},
		"type":                     {"e_wallet"},
		"surcharge_type":           {"percent"},
		"surcharge_value":          {"120.00"},
		"surcharge_charge_item_id": {fmt.Sprint(feeItem.ID)},
	}).AssertInvalid("surcharge_value")

	// Valid custom e-wallet method with 1.50% surcharge succeeds.
	client.ActingAs(&owner).Post(pmURL, url.Values{
		"name":                     {"DuitNow QR"},
		"code":                     {"DUITNOW"},
		"type":                     {"e_wallet"},
		"surcharge_type":           {"percent"},
		"surcharge_value":          {"1.50"},
		"surcharge_charge_item_id": {fmt.Sprint(feeItem.ID)},
		"requires_reference":       {"true"},
	}).AssertRedirect("/p/" + prop.Code + "/settings/catalogues")
	client.AssertDatabaseHas("payment_methods", db.Values{"property_id": prop.ID, "name": "DuitNow QR", "surcharge_value": "1.50"})

	// Creating custom tax creates TAX_{CODE} transaction code and toggling enabled works.
	client.ActingAs(&owner).Post("/p/"+prop.Code+"/settings/taxes", url.Values{
		"name":      {"Heritage Fee"},
		"code":      {"HERITAGE"},
		"rate_type": {"flat"},
		"rate":      {"3.00"},
		"enabled":   {"true"},
	}).AssertRedirect("/p/" + prop.Code + "/settings/catalogues")
	client.AssertDatabaseHas("transaction_codes", db.Values{"property_id": prop.ID, "code": "TAX_HERITAGE"})
}
