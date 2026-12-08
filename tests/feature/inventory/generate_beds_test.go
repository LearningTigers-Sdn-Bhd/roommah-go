package inventory_test

import (
	"fmt"
	"net/url"
	"reflect"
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

func TestBedLabelGeneratorLettersAndNextNumber(t *testing.T) {
	gotLetters := []string{
		inventory.BedRoomLetter(0),
		inventory.BedRoomLetter(25),
		inventory.BedRoomLetter(26),
		inventory.BedRoomLetter(27),
		inventory.BedRoomLetter(51),
		inventory.BedRoomLetter(52),
	}
	wantLetters := []string{"A", "Z", "AA", "AB", "AZ", "BA"}
	if !reflect.DeepEqual(gotLetters, wantLetters) {
		t.Fatalf("got letters %v, want %v", gotLetters, wantLetters)
	}

	if n := inventory.NextBedNumber("A", nil); n != 1 {
		t.Fatalf("expected 1 for empty labels, got %d", n)
	}
	if n := inventory.NextBedNumber("A", []string{"A1", "a4", "B7", "A-2", "Top"}); n != 5 {
		t.Fatalf("expected 5, got %d", n)
	}
	if n := inventory.NextBedNumber("Bunk.", []string{"Bunk.3"}); n != 4 {
		t.Fatalf("expected 4 for regex-meta prefix, got %d", n)
	}
	if got := inventory.BuildBedLabels("A", 2, 5); !reflect.DeepEqual(got, []string{"A5", "A6"}) {
		t.Fatalf("got labels %v, want [A5 A6]", got)
	}
}

func TestGenerateBedsBulkPickedPrefixContinueAndValidation(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOwner)
	if err := feature.For(&prop).Activate(client.Context(), features.BedRoomTypes); err != nil {
		t.Fatal(err)
	}

	dormType, _ := inventory.CreateUnitType(client.Context(), &prop, &owner, inventory.UnitTypeInput{
		Name: "Mixed Dorm", SellUnit: models.SellUnitBed, MaxAdults: 1, BaseOccupancy: 1,
	})
	privateType, _ := inventory.CreateUnitType(client.Context(), &prop, &owner, inventory.UnitTypeInput{
		Name: "Studio", MaxAdults: 2, BaseOccupancy: 2,
	})
	d1, _ := inventory.CreateUnit(client.Context(), &prop, &owner, inventory.UnitInput{UnitTypeID: dormType.ID, Name: "D1"})
	d2, _ := inventory.CreateUnit(client.Context(), &prop, &owner, inventory.UnitInput{UnitTypeID: dormType.ID, Name: "D2"})
	d3, _ := inventory.CreateUnit(client.Context(), &prop, &owner, inventory.UnitInput{UnitTypeID: dormType.ID, Name: "D3"})
	priv, _ := inventory.CreateUnit(client.Context(), &prop, &owner, inventory.UnitInput{UnitTypeID: privateType.ID, Name: "101"})
	_, _ = inventory.CreateBed(client.Context(), &prop, &owner, d3.ID, "X1")

	// Bulk generate without unit_ids fills active dorms without active beds (D1 -> A1..A3, D2 -> B1..B3; skips D3 and private 101).
	client.ActingAs(&owner).Post("/p/"+prop.Code+"/beds/generate", url.Values{"count": {"3"}}).AssertRedirect("/p/" + prop.Code + "/units")

	assertUnitBedLabels(t, client, d1.ID, []string{"A1", "A2", "A3"})
	assertUnitBedLabels(t, client, d2.ID, []string{"B1", "B2", "B3"})
	assertUnitBedLabels(t, client, d3.ID, []string{"X1"})
	assertUnitBedLabels(t, client, priv.ID, nil)

	// Calling bulk generate again when every dorm already has beds adds nothing.
	if _, err := inventory.GenerateBeds(client.Context(), &prop, &owner, inventory.GenerateBedsInput{Count: 2}); err != inventory.ErrNoDormUnitsWithoutBeds {
		t.Fatalf("expected ErrNoDormUnitsWithoutBeds, got %v", err)
	}

	// Custom prefix replaces letter, then empty prefix resumes room letter after highest active number.
	_, err := inventory.GenerateBeds(client.Context(), &prop, &owner, inventory.GenerateBedsInput{
		Count: 2, Prefix: " Bunk ", UnitIDs: []int64{d1.ID},
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = inventory.GenerateBeds(client.Context(), &prop, &owner, inventory.GenerateBedsInput{
		Count: 1, UnitIDs: []int64{d1.ID},
	})
	if err != nil {
		t.Fatal(err)
	}
	assertUnitBedLabels(t, client, d1.ID, []string{"A1", "A2", "A3", "Bunk1", "Bunk2", "A4"})

	// Archived dorm does not take a letter; picked unit keeps its letter.
	_, _ = inventory.ArchiveUnit(client.Context(), &prop, &owner, d1.ID)
	prefixes, err := inventory.PropertyBedPrefixes(client.Context(), prop.ID)
	if err != nil {
		t.Fatal(err)
	}
	if prefixes[d2.ID] != "A" || prefixes[d3.ID] != "B" {
		t.Fatalf("expected D2=A D3=B after archiving D1, got %v", prefixes)
	}

	// Validation: count bounds, prefix length, private unit, archived unit, duplicates.
	assertGenerateBedValidation(t, client, prop, owner, priv.ID, d1.ID, d2.ID)

	genLogs, _ := db.SelectOne[int64](client.Context(), "select count(*) from activity_logs where property_id = ? and event = 'bed.generated'", prop.ID)
	if genLogs != 3 {
		t.Fatalf("expected 3 bed.generated logs, got %d", genLogs)
	}
}

func assertGenerateBedValidation(t *testing.T, client *laraveltest.Client, prop models.Property, owner models.User, privID, archivedID, activeID int64) {
	t.Helper()
	for _, tc := range []struct {
		in   inventory.GenerateBedsInput
		want error
	}{
		{inventory.GenerateBedsInput{Count: 0}, inventory.ErrBedGenerateCountInvalid},
		{inventory.GenerateBedsInput{Count: 51}, inventory.ErrBedGenerateCountInvalid},
		{inventory.GenerateBedsInput{Count: 1, Prefix: strings.Repeat("a", 11)}, inventory.ErrBedGeneratePrefixInvalid},
		{inventory.GenerateBedsInput{Count: 1, UnitIDs: []int64{privID}}, inventory.ErrBedGenerateUnitsInvalid},
		{inventory.GenerateBedsInput{Count: 1, UnitIDs: []int64{archivedID}}, inventory.ErrBedGenerateUnitsInvalid},
		{inventory.GenerateBedsInput{Count: 1, UnitIDs: []int64{activeID, activeID}}, inventory.ErrBedGenerateUnitsInvalid},
	} {
		if _, err := inventory.GenerateBeds(client.Context(), &prop, &owner, tc.in); err != tc.want {
			t.Fatalf("input %+v: got err %v, want %v", tc.in, err, tc.want)
		}
	}
}

func assertUnitBedLabels(t *testing.T, client *laraveltest.Client, unitID int64, want []string) {
	t.Helper()
	beds, err := model.Query[models.Bed]().WhereEq("unit_id", unitID).WhereNull("archived_at").OrderBy("position").OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, b := range beds {
		got = append(got, b.Label)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unit %d bed labels = %v, want %v (fmt=%s)", unitID, got, want, fmt.Sprint(unitID))
	}
}
