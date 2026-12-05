package booking_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestBookingGalleryValidatesUploadsAndPublishesOnlySelectedPhotos(t *testing.T) {
	client := tests.New(t)
	fx := newDirectBooking(t, client)
	other := newDirectBooking(t, client)
	fx.publish(t, client)
	other.publish(t, client)
	base := fx.staff + "/units/" + fixtures.Itoa(fx.kind.ID)
	path := base + "/photos"
	owner := client.ActingAs(&fx.owner).From(path)
	values := url.Values{"alt_text": {"Garden view"}, "position": {"3"}}
	owner.Upload(path, values, webtest.FakeFile("image", "image.png", 1024)).AssertInvalid("image")
	owner.Upload(path, values, webtest.FakeImage("image", "garden.png", 100, 100)).AssertRedirect(path)
	owner.Upload(path, url.Values{"alt_text": {"Living room"}, "position": {"1"}},
		webtest.FakeImage("image", "living.png", 100, 100)).AssertRedirect(path)
	id, err := db.SelectOne[int64](client.Context(), "select id from booking_unit_photos where property_id = ? and alt_text = ?", fx.prop.ID, "Garden view")
	if err != nil {
		t.Fatal(err)
	}
	amenity, err := model.Query[models.BookingRegistryEntry]().WhereEq("kind", models.BookingUnitAmenity).WhereEq("name", "Wi-Fi").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	owner.PutJSON(base+"/amenities/"+fixtures.Itoa(amenity.ID), map[string]any{"active": true}).AssertRedirect(path)
	public := "/book/" + fx.prop.Code + "/units/" + fixtures.Itoa(fx.kind.ID) + "/photos/" + fixtures.Itoa(id)
	client.GetJSON(fx.base).AssertOK().AssertJSONPath("unit_galleries.0.photos.0.alt_text", "Living room").
		AssertJSONPath("unit_galleries.0.photos.1.url", public).AssertJSONPath("unit_galleries.0.amenities.0", "Wi-Fi")
	client.Get(public).AssertOK().AssertHeader("Content-Type", "image/png")
	client.Get("/book/" + other.prop.Code + "/units/" + fixtures.Itoa(fx.kind.ID) + "/photos/" + fixtures.Itoa(id)).AssertNotFound()
	owner.PutJSON(path+"/"+fixtures.Itoa(id), map[string]any{"alt_text": "Garden view", "active": false, "position": 3}).AssertRedirect(path)
	client.Get(public).AssertNotFound()
	owner.Get(path+"/"+fixtures.Itoa(id)+"/image").AssertOK().AssertHeader("Content-Type", "image/png")
	client.GetJSON(fx.base).AssertOK().AssertJSONCount("unit_galleries.0.photos", 1)
}

func TestBookingContentStaffRoutesEnforcePermissionsAndPropertyScope(t *testing.T) {
	client := tests.New(t)
	fx := newDirectBooking(t, client)
	other := newDirectBooking(t, client)
	ops := fixtures.CreateStaffWithRole(t, client, fx.prop, models.RoleOperations)
	staff := client.ActingAs(&ops)
	unit := fx.staff + "/units/" + fixtures.Itoa(fx.kind.ID)
	staff.Get(fx.staff + "/cancellation-policy").AssertForbidden()
	staff.PutJSON(fx.staff+"/cancellation-policy", nil).AssertForbidden()
	staff.Get(fx.staff + "/registry").AssertForbidden()
	staff.PutJSON(fx.staff+"/registry/1", nil).AssertForbidden()
	staff.PostJSON(fx.staff+"/registry/nearby", nil).AssertForbidden()
	staff.Get(unit + "/photos").AssertForbidden()
	staff.PostJSON(unit+"/photos", nil).AssertForbidden()
	staff.PutJSON(unit+"/photos/1", nil).AssertForbidden()
	staff.Get(unit + "/photos/1/image").AssertForbidden()
	staff.PutJSON(unit+"/amenities/1", nil).AssertForbidden()
	foreign := fx.staff + "/units/" + fixtures.Itoa(other.kind.ID)
	owner := client.ActingAs(&fx.owner)
	owner.Get(other.staff + "/registry").AssertNotFound()
	owner.Get(foreign + "/photos").AssertNotFound()
	owner.Get(foreign + "/photos/1/image").AssertNotFound()
	owner.PutJSON(foreign+"/photos/1", map[string]any{"alt_text": "Hijack", "active": true, "position": 0}).AssertNotFound()
	owner.Upload(foreign+"/photos", url.Values{"alt_text": {"Hijack"}, "position": {"0"}}, webtest.FakeImage("image", "test.png", 50, 50)).AssertNotFound()
}
