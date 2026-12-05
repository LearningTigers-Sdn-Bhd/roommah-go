package fixtures

import (
	"testing"

	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"

	"app/actions/core"
	"app/database/factories"
	"app/models"
)

func SeedUnitOwnerWorld(t *testing.T, client *laraveltest.Client) (models.Property, models.User, models.Unit, models.Unit) {
	t.Helper()
	prop := client.Create(factories.Property)
	if _, err := core.EnsurePropertySettings(client.Context(), prop.ID); err != nil {
		t.Fatal(err)
	}
	manager := CreateStaffWithRole(t, client, prop, models.RoleManager)
	ut := client.Create(factories.UnitType.For("property", prop))
	u1 := client.Create(factories.Unit.For("property", prop).For("unit_type", ut).State(func(_ *factory.Faker, u *models.Unit) { u.Name = "A-101" }))
	u2 := client.Create(factories.Unit.For("property", prop).For("unit_type", ut).State(func(_ *factory.Faker, u *models.Unit) { u.Name = "A-102" }))
	return prop, manager, u1, u2
}
