package admin_test

import (
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAdminPropertyPageShowsOwnerStatsAndPartnerOrDirect(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	ut := client.Create(factories.UnitType.For("property", prop))
	client.Create(factories.Unit.For("property", prop).For("unit_type", ut))

	client.ActingAs(&admin).Get("/admin/properties/"+prop.Code).AssertOK().
		AssertInertia("Admin/PropertyShow").
		AssertProp("property.code", prop.Code).
		AssertProp("property.status.value", string(models.PropertyLive)).
		AssertProp("owners.0.email", owner.Email).
		AssertProp("owners.0.active", true).
		AssertProp("stats.units", 1).
		AssertProp("stats.staff", 1).
		AssertProp("shell.can_invite_owner", false).
		AssertProp("shell.partner", nil).AssertProp("shell.staff_count", 1)
}

func TestAdminPropertyPageIsAdminOnlyAndUnknownCodesAreNotFound(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	prop := client.Create(factories.Property)
	staff := client.Create(factories.OwnerOf(prop))

	client.Get("/admin/properties/" + prop.Code).AssertRedirect("/login")
	client.ActingAs(&staff).Get("/admin/properties/" + prop.Code).AssertNotFound()
	client.ActingAs(&admin).Get("/admin/properties/ZZ9999").AssertNotFound()
}

func TestAdminPropertyPageOffersOwnerInviteOnlyWithoutAnActiveOwner(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	prop := client.Create(factories.Property)

	client.ActingAs(&admin).Get("/admin/properties/"+prop.Code).AssertOK().
		AssertProp("shell.can_invite_owner", true).AssertPropMissing("owners.0")
}
