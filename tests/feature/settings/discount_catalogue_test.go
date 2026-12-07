package settings_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/access"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestDiscountCatalogueLifecycle(t *testing.T) {
	client := tests.New(t).TravelTo(time.Date(2026, 10, 1, 3, 0, 0, 0, time.UTC))
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	path := "/p/" + prop.Code + "/settings/discounts"
	client = client.ActingAs(&owner)
	client.Get(path).AssertOK().AssertInertia("Settings/Discounts").
		AssertProp("discounts.0.name", "Discount").AssertProp("discounts.0.type", "open")
	ctx := client.Context()
	starter := findDiscount(t, ctx, prop.ID, "DISCOUNT")

	form := map[string]any{
		"name": " Staff rate ", "code": " staff rate ", "type": "percent", "value": "10",
		"scope": "unit_only", "allow_override": true, "active": true,
	}
	client.PostJSON(path, form).AssertRedirect(path)
	discount := findDiscount(t, ctx, prop.ID, "STAFF_RATE")
	client.AssertDatabaseHas("discounts", db.Values{"id": discount.ID, "position": 2, "value": "10.00", "allow_override": false})
	client.AssertDatabaseHas("transaction_codes", db.Values{"id": discount.TransactionCodeID, "name": "Staff rate", "category": "discount", "is_system": false})

	editPath := fmt.Sprintf("%s/%d", path, discount.ID)
	form["name"], form["code"], form["value"], form["active"] = "Crew rate", "CREW", "15", false
	client.PutJSON(editPath, form).AssertRedirect(path)
	client.AssertDatabaseHas("discounts", db.Values{"id": discount.ID, "value": "15.00", "active": false})
	client.AssertDatabaseHas("transaction_codes", db.Values{"id": discount.TransactionCodeID, "code": "CREW", "name": "Crew rate", "active": false})
	client.AssertDatabaseHas("transaction_code_versions", db.Values{"transaction_code_id": discount.TransactionCodeID, "code": "STAFF_RATE"})
	form["active"] = true
	client.PutJSON(editPath, form).AssertRedirect(path)
	client.PutJSON(editPath, form).AssertRedirect(path)
	client.AssertDatabaseHas("discounts", db.Values{"id": discount.ID, "position": 2, "active": true})
	client.AssertDatabaseHas("transaction_codes", db.Values{"id": discount.TransactionCodeID, "active": true})

	orderPath := "/p/" + prop.Code + "/settings/discount-order"
	client.PutJSON(orderPath, map[string]any{"order": []int64{discount.ID}}).AssertInvalid("order")
	client.PutJSON(orderPath, map[string]any{"order": []int64{discount.ID, discount.ID}}).AssertInvalid("order")
	client.PutJSON(orderPath, map[string]any{"order": []int64{discount.ID, starter.ID}}).AssertRedirect(path)
	client.Get(path).AssertInertia("Settings/Discounts").AssertProp("discounts.0.name", "Crew rate")
	client.PutJSON(fmt.Sprintf("%s/%d", path, starter.ID), map[string]any{
		"name": "Manager discount", "code": "MANAGER", "type": "open", "scope": "all_charges", "active": false,
	}).AssertRedirect(path)
	if err := access.SeedCatalogues(ctx, &prop); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("transaction_codes", db.Values{"id": starter.TransactionCodeID, "system_key": "discount", "code": "MANAGER", "active": false})
}

func TestDiscountPricingAndScope(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	other := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	ctx := client.Context()
	for _, property := range []*models.Property{&prop, &other} {
		if err := access.SeedCatalogues(ctx, property); err != nil {
			t.Fatal(err)
		}
	}
	path := "/p/" + prop.Code + "/settings/discounts"
	client = client.ActingAs(&owner)
	for _, invalid := range []struct{ kind, value string }{
		{"percent", ""}, {"percent", "0.5"}, {"percent", "100.01"}, {"fixed", ""}, {"fixed", "0"}, {"fixed", "1.001"},
	} {
		client.PostJSON(path, map[string]any{"name": "Test", "code": "TEST", "type": invalid.kind, "value": invalid.value,
			"scope": "all_charges", "active": true}).AssertInvalid("value")
	}
	form := map[string]any{"name": "Complaint", "code": "COMPLAINT", "type": "fixed", "value": "50",
		"scope": "selected", "active": true, "allow_override": true}
	taxID := discountCodeID(t, ctx, prop.ID, "SST")
	otherLaundry := discountCodeID(t, ctx, other.ID, "LAUNDRY")
	for _, targets := range [][]int64{nil, {taxID}, {otherLaundry}} {
		form["transaction_code_ids"] = targets
		client.PostJSON(path, form).AssertInvalid("transaction_code_ids")
	}
	laundry := discountCodeID(t, ctx, prop.ID, "LAUNDRY")
	form["transaction_code_ids"] = []int64{laundry}
	client.PostJSON(path, form).AssertRedirect(path)
	discount := findDiscount(t, ctx, prop.ID, "COMPLAINT")
	client.AssertDatabaseHas("discounts", db.Values{"id": discount.ID, "value": "50.00", "allow_override": true})
	client.AssertDatabaseHas("discount_transaction_codes", db.Values{"discount_id": discount.ID, "transaction_code_id": laundry})
	client.Get(path).AssertInertia("Settings/Discounts").AssertProp("discounts.1.transaction_code_ids.0", laundry)

	form["type"], form["value"], form["scope"], form["allow_override"] = "open", "25", "all_charges", false
	client.PutJSON(fmt.Sprintf("%s/%d", path, discount.ID), form).AssertRedirect(path)
	client.AssertDatabaseHas("discounts", db.Values{"id": discount.ID, "value": nil, "allow_override": true})
	client.AssertDatabaseMissing("discount_transaction_codes", db.Values{"discount_id": discount.ID})
	form["name"], form["code"] = "complaint", "COMPLAINT_2"
	client.PostJSON(path, form).AssertInvalid("name")
}

func TestDiscountDatabaseRejectsMissingValues(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	ctx := client.Context()
	code := models.TransactionCode{PropertyID: prop.ID, Code: "TEST", Name: "Test", Kind: models.TransactionAdjustment, Category: models.CatDiscount}
	if err := model.Create(ctx, &code); err != nil {
		t.Fatal(err)
	}
	discount := client.Create(factories.DiscountFor(code))
	for _, kind := range []models.DiscountType{models.DiscountPercent, models.DiscountFixed} {
		err := db.Transaction(ctx, func(ctx context.Context) error {
			_, err := db.Exec(ctx, `update discounts set type = ?, value = null, allow_override = false where id = ?`, kind, discount.ID)
			return err
		})
		if db.FailureOf(err) != db.CheckViolation {
			t.Errorf("expected %s to reject a null value, got %v", kind, err)
		}
	}
}

func TestDiscountCatalogueAccess(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	other := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	ctx := client.Context()
	if err := access.SeedCatalogues(ctx, &other); err != nil {
		t.Fatal(err)
	}
	foreign := findDiscount(t, ctx, other.ID, "DISCOUNT")
	path := "/p/" + prop.Code + "/settings/discounts"
	client.Get(path).AssertRedirect("/login")
	client = client.ActingAs(&owner)
	client.Get("/p/" + other.Code + "/settings/discounts").AssertNotFound()
	client.PutJSON(fmt.Sprintf("%s/%d", path, foreign.ID), map[string]any{
		"name": "Open", "code": "OPEN", "type": "open", "scope": "all_charges", "active": true,
	}).AssertNotFound()
	role, err := model.Query[models.Role]().WhereEq("property_id", prop.ID).WhereEq("default_role", models.RoleOperations).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	staff := client.Create(factories.User.State(factories.ForProperty(prop)))
	if err := model.Create(ctx, &models.PropertyMembership{PropertyID: prop.ID, UserID: staff.ID, RoleID: role.ID}); err != nil {
		t.Fatal(err)
	}
	client = client.ActingAs(&staff)
	client.Get(path).AssertForbidden()
	client.PostJSON(path, map[string]any{"name": "Open", "code": "OPEN", "type": "open", "scope": "all_charges", "active": true}).AssertForbidden()
}

func findDiscount(t *testing.T, ctx context.Context, propertyID int64, code string) models.Discount {
	t.Helper()
	id := discountCodeID(t, ctx, propertyID, code)
	discount, err := model.Query[models.Discount]().WhereEq("property_id", propertyID).WhereEq("transaction_code_id", id).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return discount
}

func discountCodeID(t *testing.T, ctx context.Context, propertyID int64, code string) int64 {
	t.Helper()
	transactionCode, err := model.Query[models.TransactionCode]().WhereEq("property_id", propertyID).WhereEq("code", code).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return transactionCode.ID
}
