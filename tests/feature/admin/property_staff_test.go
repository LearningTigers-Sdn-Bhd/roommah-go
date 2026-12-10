package admin_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestAdminPropertyStaffTabListsPeopleWithRoleAndIsAdminOnly(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))

	client.Get("/admin/properties/" + prop.Code + "/staff").AssertRedirect("/login")
	client.ActingAs(&owner).Get("/admin/properties/" + prop.Code + "/staff").AssertNotFound()

	as := client.ActingAs(&admin)
	as.Get("/admin/properties/"+prop.Code+"/staff").AssertOK().
		AssertInertia("Admin/PropertyStaff").
		AssertProp("shell.code", prop.Code).
		AssertProp("staff.0.email", owner.Email).
		AssertProp("staff.0.deactivated", false).
		AssertPropMissing("staff.1")
	as.Get("/admin/properties/ZZ9999/staff").AssertNotFound()
}
