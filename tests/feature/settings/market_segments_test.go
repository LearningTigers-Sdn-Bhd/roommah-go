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

func TestMarketSegmentCatalogue(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	staff := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOperations)
	foreign := client.Create(factories.MarketSegment)
	base := "/p/" + prop.Code + "/settings/market-segments"
	client.ActingAs(&staff).Get(base).AssertForbidden()
	client = client.ActingAs(&owner)
	client.PostJSON(base, map[string]any{"name": " Leisure "}).AssertRedirect(base)
	client.PostJSON(base, map[string]any{"name": "LEISURE"}).AssertInvalid("name")
	client.Get(base).AssertInertia("Settings/MarketSegments").AssertProp("segments.0.name", "Leisure").AssertPropMissing("segments.1")
	segment, err := model.Query[models.MarketSegment]().WhereEq("property_id", prop.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.PutJSON(fmt.Sprintf("%s/%d", base, foreign.ID), map[string]any{"name": "Leisure"}).AssertNotFound()
	edit := fmt.Sprintf("%s/%d", base, segment.ID)
	client.PutJSON(edit, map[string]any{"name": "Corporate", "active": false}).AssertRedirect(base)
	client.AssertDatabaseHas("market_segments", db.Values{"id": segment.ID, "name": "Corporate", "active": false})
	client.Delete(edit).AssertRedirect(base)
	client.Get(base).AssertInertia("Settings/MarketSegments").AssertPropMissing("segments.0")
	client.PostJSON(base, map[string]any{"name": "corporate"}).AssertRedirect(base)
}
