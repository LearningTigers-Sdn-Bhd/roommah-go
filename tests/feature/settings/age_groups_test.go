package settings_test

import (
	"testing"

	"go.laravel.com/db"

	"app/actions/core"
	"app/database/factories"
	"app/tests"
)

func TestAgeGroupsDeriveContiguousRangesAndScopeIDs(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	other := client.Create(factories.Property)
	user := client.Create(factories.OwnerOf(prop))
	for _, id := range []int64{prop.ID, other.ID} {
		if err := core.SeedPropertyAgeGroups(client.Context(), id); err != nil {
			t.Fatal(err)
		}
	}
	groups, err := core.PropertyAgeGroups(client.Context(), prop.ID)
	if err != nil {
		t.Fatal(err)
	}
	foreign, err := core.PropertyAgeGroups(client.Context(), other.ID)
	if err != nil {
		t.Fatal(err)
	}
	path := "/p/" + prop.Code + "/settings/age-groups"
	client.ActingAs(&user).Get(path).AssertInertia("Settings/AgeGroups").AssertProp("groups.1.min_age", 4)
	client.ActingAs(&user).PutJSON(path, map[string]any{"groups": []map[string]any{
		{"id": foreign[0].ID, "label": "Infant", "max_age": 2},
	}}).AssertNotFound()
	client.ActingAs(&user).PutJSON(path, map[string]any{"groups": []map[string]any{
		{"id": groups[0].ID, "label": "Infant", "max_age": 4}, {"id": groups[1].ID, "label": "Child", "max_age": 3},
	}}).AssertStatus(422)
	client.ActingAs(&user).PutJSON(path, map[string]any{"groups": []map[string]any{
		{"id": groups[1].ID, "label": "Child", "max_age": 10}, {"label": "Teen", "max_age": 15},
	}}).AssertRedirect(path)
	client.AssertDatabaseHas("property_age_groups", db.Values{"id": groups[1].ID, "min_age": 0, "max_age": 10, "active": true})
	client.AssertDatabaseHas("property_age_groups", db.Values{"property_id": prop.ID, "label": "Teen", "min_age": 11, "max_age": 15})
	client.AssertDatabaseHas("property_age_groups", db.Values{"id": groups[0].ID, "active": false})
}
