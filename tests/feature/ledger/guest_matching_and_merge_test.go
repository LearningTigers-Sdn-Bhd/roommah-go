package ledger_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions/ledger"
	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestGuestMatchesRankAndScope(t *testing.T) {
	client := tests.New(t)
	f := fixtures.CreateStayFixture(client)
	client = client.ActingAs(&f.User)
	base := "/p/" + f.Prop.Code + "/guests"
	strong := createMatchGuest(t, client, f.Prop.ID, base, "Aísyah binti Rahman", "same@example.com", "012-345 6789")
	weak := createMatchGuest(t, client, f.Prop.ID, base, "Aisyah Rahman", "other@example.com", "")
	propB := client.Create(factories.Property)
	other := client.Create(factories.Guest.For("property", propB), func(guest *models.Guest) {
		guest.Name, guest.Email = "Aisyah Rahman", new("same@example.com")
	})
	client.PostJSON(base+"/matches", map[string]any{"name": "Rahman, Aisyah", "email": " SAME@EXAMPLE.COM ", "phone": "+60 12-345-6789"}).
		AssertOK().AssertJSONCount("matches", 2).AssertJSONPath("matches.0.guest.id", strong.ID).
		AssertJSONPath("matches.0.strong", true).AssertJSONPath("matches.1.guest.id", weak.ID).AssertJSONPath("matches.1.strong", false)
	client.PostJSON(base+"/matches", map[string]any{"name": other.Name, "exclude_guest_id": strong.ID}).
		AssertOK().AssertJSONCount("matches", 1).AssertJSONPath("matches.0.guest.id", weak.ID)
}

func TestBookingNeverReusesGuestByEmailAlone(t *testing.T) {
	client := tests.New(t)
	f := fixtures.CreateStayFixture(client)
	client = client.ActingAs(&f.User)
	base := "/p/" + f.Prop.Code
	first := createMatchGuest(t, client, f.Prop.ID, base+"/guests", "First Guest", "shared@example.com", "")
	for _, booking := range []struct {
		unit int64
		name string
	}{
		{f.UnitA.ID, "Different Guest"},
		{f.UnitB.ID, "Guest, First"},
	} {
		form := groupTestUnit(f, booking.unit, 2)
		form["guest_name"], form["guest_email"] = booking.name, "SHARED@example.com"
		client.PostJSON(base+"/stays", form).AssertRedirectContains("/folio")
	}
	client.AssertDatabaseMissing("stays", db.Values{"property_id": f.Prop.ID, "unit_id": f.UnitA.ID, "guest_id": first.ID})
	client.AssertDatabaseHas("stays", db.Values{"property_id": f.Prop.ID, "unit_id": f.UnitB.ID, "guest_id": first.ID})
	client.AssertDatabaseHas("guests", db.Values{"property_id": f.Prop.ID, "name": "Different Guest", "email": "shared@example.com"})
	client.AssertDatabaseCount("guests", 2)
}

func TestGuestMergeRepointsStaysAndMovesProfile(t *testing.T) {
	client, f, existing, groupBase := groupBookingFixture(t)
	base := "/p/" + f.Prop.Code + "/guests"
	survivor := createMatchGuest(t, client, f.Prop.ID, base, "Surviving Guest", "keep@example.com", "")
	duplicate := createMatchGuest(t, client, f.Prop.ID, base, "Duplicate Guest", "ignore@example.com", "+60126000000")
	client.PostJSON(groupBase, map[string]any{"booker_id": duplicate.ID, "billing_mode": "each_pays", "units": []any{groupTestUnit(f, f.UnitA.ID, 1)}}).
		AssertRedirectContains(groupBase + "/")
	group := findTestStayGroup(t, client, f.Prop.ID)
	if err := ledger.CreateThirdPartyFolio(client.Context(), &f.Prop, &f.User, group.ID, &duplicate.ID, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(client.Context(), `insert into registration_cards (property_id, stay_id, guest_id, number)
		select property_id, id, guest_id, 'RC-MERGE' from stays where stay_group_id = ?`, group.ID); err != nil {
		t.Fatal(err)
	}
	duplicateURL := fmt.Sprintf("%s/%d", base, duplicate.ID)
	client.PostJSON(duplicateURL+"/notes", map[string]string{"body": "Prefers a quiet unit"}).AssertRedirect(duplicateURL)
	client.Post(duplicateURL+"/vip", nil).AssertRedirect(duplicateURL)
	client.PostJSON(duplicateURL+"/blacklist", map[string]string{"reason": "Unpaid damages"}).AssertRedirect(duplicateURL)
	url := fmt.Sprintf("%s/%d", base, survivor.ID)
	client.PostJSON(url+"/merge", map[string]any{"duplicate_id": duplicate.ID}).AssertRedirect(url)
	client.AssertDatabaseHas("guests", db.Values{"id": survivor.ID, "email": "keep@example.com", "phone": "+60126000000", "is_vip": true, "blacklist_reason": "Unpaid damages"})
	client.AssertDatabaseHas("guests", db.Values{"id": duplicate.ID, "name": "Duplicate Guest", "email": nil, "phone": nil, "merged_into_id": survivor.ID})
	client.AssertDatabaseHas("stays", db.Values{"property_id": f.Prop.ID, "guest_id": survivor.ID})
	client.AssertDatabaseHas("stay_groups", db.Values{"property_id": f.Prop.ID, "booker_id": survivor.ID})
	client.AssertDatabaseHas("folios", db.Values{"property_id": f.Prop.ID, "third_party_stay_group_id": group.ID, "payer_guest_id": survivor.ID})
	client.AssertDatabaseHas("registration_cards", db.Values{"property_id": f.Prop.ID, "number": "RC-MERGE", "guest_id": survivor.ID})
	client.AssertDatabaseHas("stay_guests", db.Values{"guest_id": survivor.ID, "is_primary": true})
	client.AssertDatabaseHas("guest_notes", db.Values{"property_id": f.Prop.ID, "guest_id": survivor.ID, "body": "Prefers a quiet unit"})
	client.Get(duplicateURL).AssertRedirect(url)
	client.PutJSON(duplicateURL, map[string]string{"name": "Cannot edit"}).AssertNotFound()
	next := fmt.Sprintf("%s/%d", base, existing.ID)
	client.PostJSON(next+"/merge", map[string]any{"duplicate_id": survivor.ID}).AssertRedirect(next)
	client.Get(duplicateURL).AssertRedirect(next)
}

func createMatchGuest(t *testing.T, client *laraveltest.Client, propertyID int64, base, name, email, phone string) models.Guest {
	t.Helper()
	client.PostJSON(base, map[string]string{"name": name, "email": email, "phone": phone}).AssertRedirectContains(base + "/")
	guest, err := model.Query[models.Guest]().WhereEq("property_id", propertyID).WhereEq("name", name).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return guest
}
