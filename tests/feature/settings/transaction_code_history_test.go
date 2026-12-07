package settings_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/access"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTransactionCodeHistoryTracksEffectiveDates(t *testing.T) {
	client := tests.New(t).TravelTo(time.Date(2026, 10, 1, 3, 0, 0, 0, time.UTC))
	prop := client.Create(factories.Property, func(p *models.Property) {
		p.BusinessDate = date.Date{Year: 2026, Month: 10, Day: 14}
	})
	actor := client.Create(factories.OwnerOf(prop), func(u *models.User) { u.Name = "Aina" })
	client = client.ActingAs(&actor)
	base := "/p/" + prop.Code + "/settings/catalogues"
	client.PostJSON("/p/"+prop.Code+"/settings/charge-items", map[string]any{
		"name": "Bike hire", "code": "BIKE", "category": "fee", "charging_unit": "per_item",
	}).AssertRedirect(base)
	item, err := model.Query[models.ChargeItem]().WhereEq("property_id", prop.ID).WhereEq("name", "Bike hire").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	edit := fmt.Sprintf("%s/charge-items/%d/code", base, item.ID)
	client.PutJSON(edit, map[string]any{"code": "bicycle"}).AssertRedirect(base)
	client.AssertDatabaseHas("transaction_code_versions", db.Values{"transaction_code_id": item.TransactionCodeID,
		"code": "BICYCLE", "effective_from": "2026-10-14", "changed_by": actor.ID})
	client.PutJSON(edit, map[string]any{"code": "CYCLE"}).AssertRedirect(base)
	client.PutJSON(edit, map[string]any{"code": "CYCLE"}).AssertRedirect(base)
	client.AssertDatabaseCount("transaction_code_versions", 2)
	client.AssertDatabaseHas("transaction_code_versions", db.Values{"transaction_code_id": item.TransactionCodeID,
		"code": "BIKE", "effective_from": "2026-10-01", "changed_by": nil})
	key := fmt.Sprintf("codeHistory.%d", item.TransactionCodeID)
	client.Get(base).AssertOK().AssertInertia("Settings/Catalogues").
		AssertProp(key+".0.code", "CYCLE").AssertProp(key+".0.changed_by", "Aina").
		AssertProp(key+".1.code", "BIKE").AssertProp(key+".1.effective_from", "2026-10-01")
	client.PutJSON(edit, map[string]any{"code": "LAUNDRY"}).AssertInvalid("code")
	client.PutJSON(edit, map[string]any{"code": "BAD-CODE"}).AssertInvalid("code")
	client.AssertDatabaseHas("transaction_codes", db.Values{"id": item.TransactionCodeID, "code": "CYCLE"})
}

func TestTaxRenameKeepsPostingCodeIdentity(t *testing.T) {
	client := tests.New(t).TravelTo(time.Date(2026, 10, 14, 15, 59, 0, 0, time.UTC))
	prop := client.Create(factories.Property)
	actor := client.Create(factories.OwnerOf(prop))
	if err := access.SeedCatalogues(client.Context(), &prop); err != nil {
		t.Fatal(err)
	}
	tax, err := model.Query[models.Tax]().WhereEq("property_id", prop.ID).WhereEq("code", "SST").First(client.Context())
	if err != nil || tax.TransactionCodeID == nil {
		t.Fatalf("load seeded SST: %v", err)
	}
	base := "/p/" + prop.Code + "/settings/catalogues"
	client.ActingAs(&actor).PutJSON(fmt.Sprintf("%s/taxes/%d/code", base, tax.ID), map[string]any{"code": "TAX_SERVICE"}).AssertRedirect(base)
	client.AssertDatabaseHas("taxes", db.Values{"id": tax.ID, "code": "SST", "transaction_code_id": *tax.TransactionCodeID})
	client.AssertDatabaseHas("transaction_codes", db.Values{"id": *tax.TransactionCodeID, "system_key": "sst_tax", "code": "TAX_SERVICE"})
	client.AssertDatabaseHas("transaction_code_versions", db.Values{"transaction_code_id": *tax.TransactionCodeID,
		"code": "TAX_SERVICE", "effective_from": prop.BusinessDate.String()})
	if err := access.SeedCatalogues(client.Context(), &prop); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("taxes", 2)
}
