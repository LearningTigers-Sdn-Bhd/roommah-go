package settings_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestPropertyBankAccountLifecycle(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	client = client.ActingAs(&owner)
	path := "/p/" + prop.Code + "/settings/bank-accounts"
	client.Get(path).AssertOK().AssertInertia("Settings/BankAccounts")
	other := client.Create(factories.PropertyBankAccount.For("property", prop), func(a *models.PropertyBankAccount) {
		a.BankName, a.Position = "CIMB Bank", 3
	})
	form := map[string]any{"bank_name": "  Maybank ", "account_name": "Sand Bay Resort Sdn Bhd",
		"account_number": " 5123 4567 8901 ", "swift_code": "mbbe mykl", "active": true}
	client.PostJSON(path, form).AssertRedirect(path)
	account, err := model.Query[models.PropertyBankAccount]().WhereEq("property_id", prop.ID).
		WhereEq("account_number", "5123 4567 8901").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("property_bank_accounts", db.Values{"id": account.ID, "bank_name": "Maybank", "swift_code": "MBBEMYKL", "position": 4})
	client.Get(path).AssertInertia("Settings/BankAccounts").AssertProp("accounts.0.id", other.ID)
	edit := fmt.Sprintf("%s/%d", path, account.ID)
	form["active"] = false
	client.PutJSON(edit, form).AssertRedirect(path)
	client.AssertDatabaseHas("property_bank_accounts", db.Values{"id": account.ID, "active": false})
	form["active"] = true
	client.PutJSON(edit, form).AssertRedirect(path)
	client.PutJSON(edit, form).AssertRedirect(path)
	client.AssertDatabaseHas("property_bank_accounts", db.Values{"id": account.ID, "active": true, "position": 4})
	order := "/p/" + prop.Code + "/settings/bank-account-order"
	client.PutJSON(order, map[string]any{"order": []int64{account.ID}}).AssertInvalid("order")
	client.PutJSON(order, map[string]any{"order": []int64{account.ID, other.ID}}).AssertRedirect(path)
	client.Get(path).AssertInertia("Settings/BankAccounts").AssertProp("accounts.0.id", account.ID)
	client.Delete(edit).AssertRedirect(path)
	client.AssertDatabaseHas("property_bank_accounts", db.Values{"id": account.ID, "active": false})
	client.PostJSON(path, form).AssertRedirect(path)
}

func TestPropertyBankAccountScopeAndValidation(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	operation := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOperations)
	foreign := client.Create(factories.PropertyBankAccount)
	path := "/p/" + prop.Code + "/settings/bank-accounts"
	form := map[string]any{"bank_name": "CIMB Bank", "account_name": "Sand Bay Resort Sdn Bhd",
		"account_number": foreign.AccountNumber, "swift_code": "MBBEMYKL1", "active": true}
	client.Get(path).AssertRedirect("/login")
	client.ActingAs(&operation).PostJSON(path, form).AssertForbidden()
	client = client.ActingAs(&owner)
	client.PostJSON(path, form).AssertInvalid("swift_code")
	form["swift_code"] = " "
	client.PostJSON(path, form).AssertRedirect(path)
	client.AssertDatabaseHas("property_bank_accounts", db.Values{"property_id": prop.ID, "account_number": foreign.AccountNumber, "swift_code": nil})
	client.PostJSON(path, form).AssertInvalid("account_number")
	foreignURL := fmt.Sprintf("%s/%d", path, foreign.ID)
	client.PutJSON(foreignURL, form).AssertNotFound()
	client.Delete(foreignURL).AssertNotFound()
}
