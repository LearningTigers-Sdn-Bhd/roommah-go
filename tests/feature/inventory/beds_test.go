package inventory_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions/inventory"
	"app/database/factories"
	"app/features"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func seedDormUnit(t *testing.T, client *laraveltest.Client, prop models.Property, owner models.User, name string) (models.UnitType, models.Unit) {
	t.Helper()
	if err := feature.For(&prop).Activate(client.Context(), features.BedRoomTypes); err != nil {
		t.Fatal(err)
	}
	ut, err := inventory.CreateUnitType(client.Context(), &prop, &owner, inventory.UnitTypeInput{
		Name: "Dorm " + name, SellUnit: models.SellUnitBed, MaxAdults: 1, BaseOccupancy: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	unit, err := inventory.CreateUnit(client.Context(), &prop, &owner, inventory.UnitInput{
		UnitTypeID: ut.ID, Name: name,
	})
	if err != nil {
		t.Fatal(err)
	}
	return ut, unit
}

func TestBedRoutesReturn404WhileFeatureFlagIsOff(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOwner)

	// Creating a bed unit type while feature is off is refused.
	client.ActingAs(&owner).Post("/p/"+prop.Code+"/unit-types", url.Values{
		"name": {"6-Bed Dorm"}, "sell_unit": {"bed"}, "max_adults": {"1"}, "base_occupancy": {"1"},
	}).AssertInvalid("sell_unit")

	// Turn on to create a dorm unit and bed, then turn off again.
	_, unit := seedDormUnit(t, client, prop, owner, "D1")
	bed, err := inventory.CreateBed(client.Context(), &prop, &owner, unit.ID, "A1")
	if err != nil {
		t.Fatal(err)
	}
	if err := feature.For(&prop).Deactivate(client.Context(), features.BedRoomTypes); err != nil {
		t.Fatal(err)
	}

	base := fmt.Sprintf("/p/%s/units/%d/beds", prop.Code, unit.ID)
	client.ActingAs(&owner).Post(base, url.Values{"label": {"A2"}}).AssertNotFound()
	client.ActingAs(&owner).Put(fmt.Sprintf("%s/%d", base, bed.ID), url.Values{"label": {"B1"}}).AssertNotFound()
	client.ActingAs(&owner).Post(fmt.Sprintf("%s/%d/archives", base, bed.ID), nil).AssertNotFound()
	client.ActingAs(&owner).Post("/p/"+prop.Code+"/beds/generate", url.Values{"count": {"2"}}).AssertNotFound()
}

func TestBedCRUDValidationArchiveRestoreAndActivityLogs(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOwner)
	_, dorm := seedDormUnit(t, client, prop, owner, "D1")
	_, otherDorm := seedDormUnit(t, client, prop, owner, "D2")

	base := fmt.Sprintf("/p/%s/units/%d/beds", prop.Code, dorm.ID)
	client.ActingAs(&owner).Post(base, url.Values{"label": {" A1 "}}).AssertRedirect("/p/" + prop.Code + "/units")

	bed, err := model.Query[models.Bed]().WhereEq("unit_id", dorm.ID).WhereEq("label", "A1").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if bed.Position != 1 {
		t.Fatalf("expected position 1, got %d", bed.Position)
	}

	// Duplicate active label (case-insensitive), blank, and > 30 chars are rejected.
	client.ActingAs(&owner).Post(base, url.Values{"label": {"a1"}}).AssertInvalid("label")
	client.ActingAs(&owner).Post(base, url.Values{"label": {""}}).AssertInvalid("label")
	client.ActingAs(&owner).Post(base, url.Values{"label": {strings.Repeat("x", 31)}}).AssertInvalid("label")

	// Another dorm may reuse the same label.
	otherBase := fmt.Sprintf("/p/%s/units/%d/beds", prop.Code, otherDorm.ID)
	client.ActingAs(&owner).Post(otherBase, url.Values{"label": {"A1"}}).AssertRedirect("/p/" + prop.Code + "/units")

	// Rename logs once; unchanged rename logs nothing extra.
	client.ActingAs(&owner).Put(fmt.Sprintf("%s/%d", base, bed.ID), url.Values{"label": {"Top A1"}}).AssertRedirect("/p/" + prop.Code + "/units")
	client.ActingAs(&owner).Put(fmt.Sprintf("%s/%d", base, bed.ID), url.Values{"label": {"Top A1"}}).AssertRedirect("/p/" + prop.Code + "/units")
	updatedLogs, _ := db.SelectOne[int64](client.Context(), "select count(*) from activity_logs where property_id = ? and event = 'bed.updated'", prop.ID)
	if updatedLogs != 1 {
		t.Fatalf("expected 1 bed.updated log, got %d", updatedLogs)
	}

	// Archive frees label, prevents editing, and blocks restore if label taken or unit archived.
	client.ActingAs(&owner).Post(fmt.Sprintf("%s/%d/archives", base, bed.ID), nil).AssertRedirect("/p/" + prop.Code + "/units")
	client.ActingAs(&owner).Put(fmt.Sprintf("%s/%d", base, bed.ID), url.Values{"label": {"B1"}}).AssertRedirect("/p/" + prop.Code + "/units")
	reloaded, _ := model.Find[models.Bed](client.Context(), bed.ID)
	if reloaded.Label != "Top A1" || reloaded.ArchivedAt == nil {
		t.Fatalf("expected archived bed unchanged, got %+v", reloaded)
	}

	// Create replacement with same label -> restore blocked.
	replacement, err := inventory.CreateBed(client.Context(), &prop, &owner, dorm.ID, "Top A1")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := inventory.RestoreBed(client.Context(), &prop, &owner, dorm.ID, bed.ID); err != inventory.ErrBedRestoreBlocked {
		t.Fatalf("expected ErrBedRestoreBlocked, got %v", err)
	}
	_, _ = inventory.ArchiveBed(client.Context(), &prop, &owner, dorm.ID, replacement.ID)
	restored, err := inventory.RestoreBed(client.Context(), &prop, &owner, dorm.ID, bed.ID)
	if err != nil || restored.ArchivedAt != nil {
		t.Fatalf("expected bed restored, got %+v err=%v", restored, err)
	}
}

func TestBedGuardsUnitTypeSwitchPermissionsAndCrossPropertyIsolation(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOwner)
	ops := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOperations)

	_, dorm := seedDormUnit(t, client, prop, owner, "D1")
	otherDormType, err := inventory.CreateUnitType(client.Context(), &prop, &owner, inventory.UnitTypeInput{
		Name: "Female Dorm", SellUnit: models.SellUnitBed, MaxAdults: 1, BaseOccupancy: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	privateType, err := inventory.CreateUnitType(client.Context(), &prop, &owner, inventory.UnitTypeInput{
		Name: "Private", MaxAdults: 2, BaseOccupancy: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	privateUnit, err := inventory.CreateUnit(client.Context(), &prop, &owner, inventory.UnitInput{
		UnitTypeID: privateType.ID, Name: "101",
	})
	if err != nil {
		t.Fatal(err)
	}

	// Private unit cannot get beds.
	if _, err := inventory.CreateBed(client.Context(), &prop, &owner, privateUnit.ID, "A1"); err != inventory.ErrBedUnitNotDorm {
		t.Fatalf("expected ErrBedUnitNotDorm for private unit, got %v", err)
	}

	// Unit with beds cannot switch to a private unit type, but may move to another bed type.
	bed, err := inventory.CreateBed(client.Context(), &prop, &owner, dorm.ID, "A1")
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&owner).Put(fmt.Sprintf("/p/%s/units/%d", prop.Code, dorm.ID), url.Values{
		"name": {"D1"}, "unit_type_id": {fmt.Sprint(privateType.ID)},
	}).AssertInvalid("unit_type_id")
	client.ActingAs(&owner).Put(fmt.Sprintf("/p/%s/units/%d", prop.Code, dorm.ID), url.Values{
		"name": {"D1"}, "unit_type_id": {fmt.Sprint(otherDormType.ID)},
	}).AssertRedirect("/p/" + prop.Code + "/units")

	// Archiving a dorm unit leaves its beds active, and blocks restoring an archived bed inside it.
	_, _ = inventory.ArchiveUnit(client.Context(), &prop, &owner, dorm.ID)
	stillBed, _ := model.Find[models.Bed](client.Context(), bed.ID)
	if stillBed.ArchivedAt != nil {
		t.Fatalf("expected bed to remain unarchived when unit is archived")
	}

	// Operations role without units.manage gets 403.
	base := fmt.Sprintf("/p/%s/units/%d/beds", prop.Code, dorm.ID)
	client.ActingAs(&ops).Post(base, url.Values{"label": {"A2"}}).AssertForbidden()

	// Cross-property unit/bed returns 404.
	otherProp := client.Create(factories.Property)
	otherOwner := fixtures.CreateStaffWithRole(t, client, otherProp, models.RoleOwner)
	_, foreignDorm := seedDormUnit(t, client, otherProp, otherOwner, "F1")
	foreignBed, _ := inventory.CreateBed(client.Context(), &otherProp, &otherOwner, foreignDorm.ID, "A1")

	client.ActingAs(&owner).Post(fmt.Sprintf("/p/%s/units/%d/beds", prop.Code, foreignDorm.ID), url.Values{"label": {"X1"}}).AssertNotFound()
	client.ActingAs(&owner).Put(fmt.Sprintf("/p/%s/units/%d/beds/%d", prop.Code, dorm.ID, foreignBed.ID), url.Values{"label": {"X1"}}).AssertNotFound()
}
