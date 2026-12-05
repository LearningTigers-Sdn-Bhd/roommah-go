package fixtures

import (
	"fmt"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions/access"
	"app/database/factories"
	"app/models"
)

func SeedRoleByDefault(t *testing.T, client *laraveltest.Client, prop models.Property, def models.DefaultRole) models.Role {
	t.Helper()
	if err := access.SeedDefaultRoles(client.Context(), &prop); err != nil {
		t.Fatal(err)
	}
	role, err := model.Query[models.Role]().WhereEq("property_id", prop.ID).WhereEq("default_role", def).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return role
}

func AttachMembership(t *testing.T, client *laraveltest.Client, prop models.Property, user models.User, role models.Role) {
	t.Helper()
	m := models.PropertyMembership{PropertyID: prop.ID, UserID: user.ID, RoleID: role.ID}
	if err := model.Create(client.Context(), &m); err != nil {
		t.Fatal(err)
	}
}

func Itoa(id int64) string {
	return fmt.Sprintf("%d", id)
}

func CreateStaffWithRole(t *testing.T, client *laraveltest.Client, prop models.Property, role models.DefaultRole) models.User {
	t.Helper()
	r := SeedRoleByDefault(t, client, prop, role)
	u := client.Create(factories.User.State(factories.ForProperty(prop)))
	AttachMembership(t, client, prop, u, r)
	return u
}
