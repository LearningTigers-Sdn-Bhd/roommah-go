package facilities_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/ledger"
	"app/database/factories"
	"app/models"
	"app/tests/fixtures"
)

func TestEventPayerOptionsHideGuestsWithoutGuestAccess(t *testing.T) {
	w := newWorld(t)
	ctx := w.client.Context()
	role := models.Role{PropertyID: w.prop.ID, Name: "Events desk"}
	if err := model.Create(ctx, &role); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "insert into role_permissions (role_id, permission) values (?, ?)", role.ID, models.PermEventsView); err != nil {
		t.Fatal(err)
	}
	desk := w.client.Create(factories.User.State(factories.ForProperty(*w.prop)))
	fixtures.AttachMembership(t, w.client, *w.prop, desk, role)

	ev, err := ledger.CreateEvent(ctx, w.prop, w.owner, ledger.EventInput{
		Name: "Board dinner", Status: models.EventConfirmed, StartsOn: w.prop.BusinessDate, EndsOn: w.prop.BusinessDate, NewGuestName: "Aminah Yusof",
	})
	if err != nil {
		t.Fatal(err)
	}
	show := "/p/" + w.prop.Code + "/events/" + itoa(ev.ID)
	w.client.ActingAs(w.owner).Get(show).AssertOK().AssertProp("guests.0.name", "Aminah Yusof")
	w.client.ActingAs(&desk).Get(show).AssertOK().AssertPropMissing("guests.0")
}
