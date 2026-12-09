package transport_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests/fixtures"
)

func TestBoatBoardHidesGuestsWithoutGuestAccess(t *testing.T) {
	f := setup(t, false)
	route := f.route(t, models.TransportBoat, nil, nil)
	dep := f.departure(t, route.ID, models.DirectionIn, "09:00", "09:45", nil)
	f.boatLeg(dep)
	role := models.Role{PropertyID: f.Prop.ID, Name: "Jetty crew"}
	must(t, model.Create(f.client.Context(), &role))
	_, err := db.Exec(f.client.Context(), "insert into role_permissions (role_id, permission) values (?, ?)", role.ID, models.PermReservationsView)
	must(t, err)
	crew := f.client.Create(factories.User.State(factories.ForProperty(f.Prop)))
	fixtures.AttachMembership(t, f.client, f.Prop, crew, role)
	client := f.client.ActingAs(&crew)

	board, day := f.base+"/boats", f.stay.ArrivalDate.String()
	client.Get(board).AssertInertia("Operations/Boats").AssertProp("board.legs.0.guest", "")
	client.PostJSON(board+"/manifest", map[string]any{"date": day, "format": "csv"}).
		AssertOK().AssertDontSee("Aisyah Wong")
}
