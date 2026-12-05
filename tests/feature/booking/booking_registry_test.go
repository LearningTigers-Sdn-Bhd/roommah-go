package booking_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestBookingRegistrySharesApprovedPlacesAndKeepsLocalDetails(t *testing.T) {
	client := tests.New(t)
	fx := newDirectBooking(t, client)
	other := newDirectBooking(t, client)
	fx.publish(t, client)
	other.publish(t, client)
	admin := client.Create(factories.User.State(factories.Admin))
	ctx := client.Context()
	adminPath := "/admin/booking-registry"
	client.ActingAs(&admin).Get(adminPath).AssertOK().AssertInertia("Admin/BookingRegistry")
	client.ActingAs(&fx.owner).Get(adminPath).AssertNotFound()
	client.ActingAs(&fx.owner).From(fx.staff+"/registry").PostJSON(fx.staff+"/registry/nearby", map[string]string{
		"name": "Pangkor Jetty", "url": "https://maps.example.test/pangkor-jetty",
	}).AssertRedirect(fx.staff + "/registry")
	entry, err := model.Query[models.BookingRegistryEntry]().WhereEq("name", "Pangkor Jetty").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	otherPick := other.staff + "/registry/" + fixtures.Itoa(entry.ID)
	selection := map[string]any{"active": true, "display_name": "My arrival jetty", "description": "Ferry to Pangkor", "position": 4}
	client.ActingAs(&other.owner).PutJSON(otherPick, selection).AssertNotFound()
	client.GetJSON(fx.base).AssertOK().AssertSee("Pangkor Jetty")
	client.GetJSON(other.base).AssertOK().AssertDontSee("Pangkor Jetty")
	update := map[string]any{
		"kind": "nearby", "category_id": nil, "name": entry.Name, "url": entry.URL, "status": "approved", "position": 0,
	}
	adminEntry := adminPath + "/entries/" + fixtures.Itoa(entry.ID)
	client.ActingAs(&admin).From(adminPath).PutJSON(adminEntry, update).AssertRedirect(adminPath)
	client.ActingAs(&other.owner).From(other.staff+"/registry").PutJSON(otherPick, selection).AssertRedirect(other.staff + "/registry")
	client.GetJSON(other.base).AssertOK().AssertSee("My arrival jetty").AssertSee("Ferry to Pangkor")
	client.GetJSON(fx.base).AssertOK().AssertSee("Pangkor Jetty").AssertDontSee("My arrival jetty")
	update["status"] = "rejected"
	client.ActingAs(&admin).From(adminPath).PutJSON(adminEntry, update).AssertRedirect(adminPath)
	client.GetJSON(other.base).AssertOK().AssertDontSee("My arrival jetty")
	client.GetJSON(fx.base).AssertOK().AssertDontSee("Pangkor Jetty")
	client.AssertDatabaseHas("booking_registry_links", db.Values{"entry_id": entry.ID, "property_id": other.prop.ID, "active": false})
	client.AssertDatabaseHas("staff_notifications", db.Values{
		"property_id": other.prop.ID, "user_id": other.owner.ID, "notification_type": models.NotifNearbyPlaceRemoved,
		"body": "My arrival jetty was removed from your nearby places.",
	})
}

func TestBookingRegistryKeepsRetiredAmenityOnlyOnExistingProperties(t *testing.T) {
	client := tests.New(t)
	fx := newDirectBooking(t, client)
	other := newDirectBooking(t, client)
	fx.publish(t, client)
	other.publish(t, client)
	admin := client.Create(factories.User.State(factories.Admin))
	ctx := client.Context()
	entry, err := model.Query[models.BookingRegistryEntry]().WhereEq("kind", models.BookingPropertyAmenity).WhereEq("name", "Surau").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	pick := fx.staff + "/registry/" + fixtures.Itoa(entry.ID)
	client.ActingAs(&fx.owner).From(fx.staff+"/registry").PutJSON(pick, map[string]bool{"active": true}).AssertRedirect(fx.staff + "/registry")
	client.GetJSON(fx.base).AssertOK().AssertSee(entry.Name)
	adminPath := "/admin/booking-registry"
	client.ActingAs(&admin).From(adminPath).PutJSON(adminPath+"/entries/"+fixtures.Itoa(entry.ID), map[string]any{
		"kind": entry.Kind, "category_id": entry.CategoryID, "name": entry.Name, "status": "retired", "position": entry.Position,
	}).AssertRedirect(adminPath)
	client.ActingAs(&other.owner).PutJSON(other.staff+"/registry/"+fixtures.Itoa(entry.ID), map[string]bool{"active": true}).AssertNotFound()
	client.GetJSON(fx.base).AssertOK().AssertSee(entry.Name)
	client.ActingAs(&fx.owner).From(fx.staff+"/registry").PutJSON(pick, map[string]bool{"active": false}).AssertRedirect(fx.staff + "/registry")
	client.ActingAs(&fx.owner).PutJSON(pick, map[string]bool{"active": true}).AssertNotFound()
	client.GetJSON(fx.base).AssertOK().AssertDontSee(entry.Name)
}
