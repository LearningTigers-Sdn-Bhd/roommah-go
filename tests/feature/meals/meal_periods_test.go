package meals_test

import (
	"fmt"
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"

	"app/actions/core"
	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func seededMealPeriodProperty(t *testing.T, client *laraveltest.Client) (models.User, models.Property) {
	t.Helper()
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	if err := core.SeedMealPeriods(client.Context(), prop.ID); err != nil {
		t.Fatal(err)
	}
	return owner, prop
}

func mealPeriodsPayload(
	t *testing.T,
	client *laraveltest.Client,
	prop models.Property,
	changes map[string]map[string]any,
	extra ...map[string]any,
) map[string]any {
	t.Helper()
	periods, err := core.MealPeriods(client.Context(), prop.ID)
	if err != nil {
		t.Fatal(err)
	}
	rows := make([]map[string]any, 0, len(periods)+len(extra))
	for _, p := range periods {
		row := map[string]any{
			"id":        p.ID,
			"name":      p.Name,
			"starts_at": p.StartsAt,
			"ends_at":   p.EndsAt,
			"active":    p.Active,
		}
		for k, v := range changes[p.Name] {
			row[k] = v
		}
		rows = append(rows, row)
	}
	rows = append(rows, extra...)
	return map[string]any{"meal_periods": rows}
}

func newMealPeriodRow(overrides map[string]any) map[string]any {
	row := map[string]any{
		"id": nil, "name": "Hi-tea", "starts_at": "15:30", "ends_at": "17:00", "active": true,
	}
	for k, v := range overrides {
		row[k] = v
	}
	return row
}

func mealPeriodNames(t *testing.T, client *laraveltest.Client, propertyID int64) []string {
	t.Helper()
	periods, err := core.MealPeriods(client.Context(), propertyID)
	if err != nil {
		t.Fatal(err)
	}
	out := make([]string, len(periods))
	for i, p := range periods {
		out[i] = p.Name
	}
	return out
}

func mealPeriodActivityCount(t *testing.T, client *laraveltest.Client, propertyID int64) int64 {
	t.Helper()
	n, err := db.SelectOne[int64](client.Context(),
		"select count(*) from activity_logs where property_id = ? and event = 'meal_periods.updated'", propertyID)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestDefaultMealPeriodsExposeNamesTimesAndWindows(t *testing.T) {
	if models.DefaultMealBreakfast.Label() != "Breakfast" ||
		models.DefaultMealBreakfast.StartsAt() != "07:00" ||
		models.DefaultMealBreakfast.EndsAt() != "10:00" ||
		models.DefaultMealBreakfast.InclusionStart() != models.InclusionStartDayAfterArrival ||
		models.DefaultMealBreakfast.InclusionEnd() != models.InclusionEndDepartureDay {
		t.Fatal("unexpected Breakfast defaults")
	}
	if models.DefaultMealLunch.StartsAt() != "12:00" ||
		models.DefaultMealLunch.EndsAt() != "14:30" ||
		models.DefaultMealLunch.InclusionStart() != models.InclusionStartArrivalDay ||
		models.DefaultMealLunch.InclusionEnd() != models.InclusionEndDepartureDay {
		t.Fatal("unexpected Lunch defaults")
	}
	if models.DefaultMealDinner.StartsAt() != "19:00" ||
		models.DefaultMealDinner.EndsAt() != "22:00" ||
		models.DefaultMealDinner.InclusionStart() != models.InclusionStartArrivalDay ||
		models.DefaultMealDinner.InclusionEnd() != models.InclusionEndNightBeforeDeparture {
		t.Fatal("unexpected Dinner defaults")
	}
	got, ok := models.DefaultMealPeriodFromName("  bReAkFaSt ")
	if !ok || got != models.DefaultMealBreakfast {
		t.Fatalf("expected DefaultMealBreakfast, got %q (ok=%v)", got, ok)
	}
	if _, ok := models.DefaultMealPeriodFromName("Hi-tea"); ok {
		t.Fatal("did not expect custom period to match default")
	}
}

func TestSeedMealPeriodsIsIdempotent(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)

	if err := core.SeedMealPeriods(client.Context(), prop.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(client.Context(),
		"update meal_periods set name = 'Midday meal', active = false where property_id = ? and name = 'Lunch'",
		prop.ID); err != nil {
		t.Fatal(err)
	}
	if err := core.SeedMealPeriods(client.Context(), prop.ID); err != nil {
		t.Fatal(err)
	}

	periods, err := core.MealPeriods(client.Context(), prop.ID)
	if err != nil {
		t.Fatal(err)
	}
	wantNames := []string{"Breakfast", "Midday meal", "Dinner"}
	wantStarts := []string{"07:00", "12:00", "19:00"}
	wantEnds := []string{"10:00", "14:30", "22:00"}
	if len(periods) != 3 {
		t.Fatalf("expected 3 periods, got %d", len(periods))
	}
	for i, p := range periods {
		if p.Name != wantNames[i] || p.StartsAt != wantStarts[i] || p.EndsAt != wantEnds[i] {
			t.Fatalf("row %d: got %+v", i, p)
		}
	}
	if periods[1].Active {
		t.Fatal("expected Midday meal to remain inactive after re-seeding")
	}
}

func TestMealPeriodsPageListsScopedPeriodsByStartTime(t *testing.T) {
	client := tests.New(t)
	owner, prop := seededMealPeriodProperty(t, client)
	client.Create(factories.MealPeriod.For("property", prop).State(func(_ *factory.Faker, p *models.MealPeriod) {
		p.Name, p.StartsAt, p.EndsAt, p.Active = "Supper", "22:30", "23:30", false
	}))
	other := client.Create(factories.Property)
	client.Create(factories.MealPeriod.For("property", other).State(func(_ *factory.Faker, p *models.MealPeriod) {
		p.Name = "Other property"
	}))

	client.ActingAs(&owner).
		Get("/p/"+prop.Code+"/settings/meal-periods").
		AssertOK().
		AssertInertia("Settings/MealPeriods").
		AssertProp("maxPeriods", core.MaxMealPeriods).
		AssertProp("mealPeriods.0.name", "Breakfast").
		AssertProp("mealPeriods.0.starts_at", "07:00").
		AssertProp("mealPeriods.0.ends_at", "10:00").
		AssertProp("mealPeriods.3.name", "Supper")
}

func TestMealPeriodsSaveAddTouchingAndSwapNames(t *testing.T) {
	client := tests.New(t)
	owner, prop := seededMealPeriodProperty(t, client)
	path := "/p/" + prop.Code + "/settings/meal-periods"

	client.ActingAs(&owner).
		PutJSON(path, mealPeriodsPayload(t, client, prop, nil, newMealPeriodRow(map[string]any{"name": " Hi-tea "}))).
		AssertRedirect(path)
	if got := mealPeriodNames(t, client, prop.ID); !slices.Equal(got, []string{"Breakfast", "Lunch", "Hi-tea", "Dinner"}) {
		t.Fatalf("unexpected period order: %v", got)
	}
	if n := mealPeriodActivityCount(t, client, prop.ID); n != 1 {
		t.Fatalf("expected 1 activity entry, got %d", n)
	}

	// Touching boundaries (10:00..12:00) are allowed.
	client.ActingAs(&owner).
		PutJSON(path, mealPeriodsPayload(t, client, prop, nil, newMealPeriodRow(map[string]any{
			"name": "Brunch", "starts_at": "10:00", "ends_at": "12:00",
		}))).
		AssertRedirect(path)
	if got := mealPeriodNames(t, client, prop.ID); len(got) != 5 {
		t.Fatalf("expected 5 periods, got %v", got)
	}

	// Swap names between Lunch and Dinner in one save.
	client.ActingAs(&owner).
		PutJSON(path, mealPeriodsPayload(t, client, prop, map[string]map[string]any{
			"Lunch":  {"name": "Dinner"},
			"Dinner": {"name": "Lunch"},
		})).
		AssertRedirect(path)
	if got := mealPeriodNames(t, client, prop.ID); !slices.Equal(got, []string{"Breakfast", "Brunch", "Dinner", "Hi-tea", "Lunch"}) {
		t.Fatalf("unexpected swapped names: %v", got)
	}
}

func TestMealPeriodsValidationRules(t *testing.T) {
	cases := []struct {
		name      string
		overrides map[string]any
		field     string
	}{
		{"name is required", map[string]any{"name": ""}, "name"},
		{"name is unique ignoring case", map[string]any{"name": "lUnCh"}, "name"},
		{"start is required", map[string]any{"starts_at": ""}, "starts_at"},
		{"start is a time", map[string]any{"starts_at": "25:99"}, "starts_at"},
		{"end is a time", map[string]any{"ends_at": "late"}, "ends_at"},
		{"end is after start", map[string]any{"starts_at": "17:00", "ends_at": "15:30"}, "ends_at"},
		{"end differs from start", map[string]any{"starts_at": "17:00", "ends_at": "17:00"}, "ends_at"},
		{"overlaps the start of lunch", map[string]any{"starts_at": "11:00", "ends_at": "13:00"}, "ends_at"},
		{"sits inside dinner", map[string]any{"starts_at": "20:00", "ends_at": "21:00"}, "ends_at"},
		{"contains breakfast", map[string]any{"starts_at": "06:00", "ends_at": "11:00"}, "ends_at"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client := tests.New(t)
			owner, prop := seededMealPeriodProperty(t, client)
			path := "/p/" + prop.Code + "/settings/meal-periods"

			client.ActingAs(&owner).
				PutJSON(path, mealPeriodsPayload(t, client, prop, nil, newMealPeriodRow(tc.overrides))).
				AssertStatus(422).
				AssertInvalid("meal_periods.3." + tc.field)

			if got := mealPeriodNames(t, client, prop.ID); len(got) != 3 {
				t.Fatalf("expected 3 periods unchanged, got %d", len(got))
			}
		})
	}

	t.Run("two new overlapping periods and max 12 refused", func(t *testing.T) {
		client := tests.New(t)
		owner, prop := seededMealPeriodProperty(t, client)
		path := "/p/" + prop.Code + "/settings/meal-periods"

		client.ActingAs(&owner).
			PutJSON(path, mealPeriodsPayload(t, client, prop, nil,
				newMealPeriodRow(map[string]any{"name": "Tea", "starts_at": "15:00", "ends_at": "16:00"}),
				newMealPeriodRow(map[string]any{"name": "Hi-tea", "starts_at": "15:30", "ends_at": "17:00"}),
			)).
			AssertStatus(422).
			AssertInvalid("meal_periods.4.ends_at")

		tooMany := make([]map[string]any, 0, 10)
		for i := range 10 {
			tooMany = append(tooMany, newMealPeriodRow(map[string]any{
				"name": fmt.Sprintf("Extra %d", i), "starts_at": "15:00", "ends_at": "15:30", "active": false,
			}))
		}
		client.ActingAs(&owner).
			PutJSON(path, mealPeriodsPayload(t, client, prop, nil, tooMany...)).
			AssertStatus(422).
			AssertInvalid("meal_periods")
	})
}

func TestMealPeriodsInactiveOverlapEditAndReactivation(t *testing.T) {
	client := tests.New(t)
	owner, prop := seededMealPeriodProperty(t, client)
	path := "/p/" + prop.Code + "/settings/meal-periods"

	// Edit Lunch, keeping its ID and not blocked by its own old times.
	periods, _ := core.MealPeriods(client.Context(), prop.ID)
	lunchID := periods[1].ID
	client.ActingAs(&owner).
		PutJSON(path, mealPeriodsPayload(t, client, prop, map[string]map[string]any{
			"Lunch": {"name": " Midday meal ", "starts_at": "12:30", "ends_at": "15:00"},
		})).
		AssertRedirect(path)
	client.AssertDatabaseHas("meal_periods", db.Values{"id": lunchID, "name": "Midday meal", "starts_at": "12:30", "ends_at": "15:00"})

	// Editing times into Dinner is refused on Dinner's position (index 2).
	client.ActingAs(&owner).
		PutJSON(path, mealPeriodsPayload(t, client, prop, map[string]map[string]any{
			"Midday meal": {"ends_at": "19:30"},
		})).
		AssertStatus(422).
		AssertInvalid("meal_periods.2.ends_at")

	// Deactivating Midday meal lets an overlapping active Brunch be added, and inactive overlaps are allowed.
	client.ActingAs(&owner).
		PutJSON(path, mealPeriodsPayload(t, client, prop,
			map[string]map[string]any{"Midday meal": {"active": false}},
			newMealPeriodRow(map[string]any{"name": "Brunch", "starts_at": "13:00", "ends_at": "14:00", "active": true}),
			newMealPeriodRow(map[string]any{"name": "Off-season", "starts_at": "13:15", "ends_at": "13:45", "active": false}),
		)).
		AssertRedirect(path)

	// Reactivating Midday meal into active Brunch is refused.
	client.ActingAs(&owner).
		PutJSON(path, mealPeriodsPayload(t, client, prop, map[string]map[string]any{
			"Midday meal": {"active": true},
		})).
		AssertStatus(422)
	client.AssertDatabaseHas("meal_periods", db.Values{"id": lunchID, "active": false})
}

func TestMealPeriodsDeactivateNoOpAndStaleList(t *testing.T) {
	client := tests.New(t)
	owner, prop := seededMealPeriodProperty(t, client)
	path := "/p/" + prop.Code + "/settings/meal-periods"

	// No-op save logs nothing.
	client.ActingAs(&owner).PutJSON(path, mealPeriodsPayload(t, client, prop, nil)).AssertRedirect(path)
	if n := mealPeriodActivityCount(t, client, prop.ID); n != 0 {
		t.Fatalf("expected 0 activity logs on no-op, got %d", n)
	}

	// Deactivating once logs once; saving the same deactivated list again logs nothing.
	client.ActingAs(&owner).PutJSON(path, mealPeriodsPayload(t, client, prop, map[string]map[string]any{
		"Lunch": {"active": false},
	})).AssertRedirect(path)
	client.ActingAs(&owner).PutJSON(path, mealPeriodsPayload(t, client, prop, nil)).AssertRedirect(path)
	if n := mealPeriodActivityCount(t, client, prop.ID); n != 1 {
		t.Fatalf("expected 1 activity log after deactivate + no-op, got %d", n)
	}

	// Omitting a saved period is refused as stale without writing or logging.
	payload := mealPeriodsPayload(t, client, prop, nil)
	list := payload["meal_periods"].([]map[string]any)
	payload["meal_periods"] = list[:len(list)-1]
	client.ActingAs(&owner).PutJSON(path, payload).AssertRedirect(path)
	if got := mealPeriodNames(t, client, prop.ID); len(got) != 3 {
		t.Fatalf("expected 3 periods preserved on stale save, got %d", len(got))
	}
	if n := mealPeriodActivityCount(t, client, prop.ID); n != 1 {
		t.Fatalf("expected still 1 activity log after stale save, got %d", n)
	}
}

func TestMealPeriodsPermissionsAndPropertyScoping(t *testing.T) {
	client := tests.New(t)
	owner, prop := seededMealPeriodProperty(t, client)
	ops := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOperations)
	other := client.Create(factories.Property)
	otherPeriod := client.Create(factories.MealPeriod.For("property", other))

	path := "/p/" + prop.Code + "/settings/meal-periods"
	client.ActingAs(&ops).Get(path).AssertForbidden()
	client.ActingAs(&ops).PutJSON(path, map[string]any{"meal_periods": []any{}}).AssertForbidden()
	client.ActingAs(&owner).Get("/p/" + other.Code + "/settings/meal-periods").AssertNotFound()
	client.ActingAs(&owner).
		PutJSON(path, map[string]any{"meal_periods": []map[string]any{
			newMealPeriodRow(map[string]any{"id": otherPeriod.ID}),
		}}).
		AssertStatus(422).
		AssertInvalid("meal_periods.0.id")
}

func TestMealPeriodsDatabaseConstraints(t *testing.T) {
	cases := []struct {
		name  string
		label string
		start string
		end   string
	}{
		{"end after start", "Tea", "16:00", "15:00"},
		{"end differs from start", "Tea", "16:00", "16:00"},
		{"trimmed name", " Tea ", "15:00", "16:00"},
		{"non-empty name", "", "15:00", "16:00"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client := tests.New(t)
			prop := client.Create(factories.Property)
			_, err := db.Exec(client.Context(),
				"insert into meal_periods (property_id, name, starts_at, ends_at, active) values (?, ?, ?, ?, true)",
				prop.ID, tc.label, tc.start, tc.end)
			if err == nil {
				t.Fatalf("expected DB constraint error for %s", tc.name)
			}
		})
	}

	t.Run("case-insensitive unique name per property", func(t *testing.T) {
		client := tests.New(t)
		prop := client.Create(factories.Property)
		_, err := db.Exec(client.Context(),
			"insert into meal_periods (property_id, name, starts_at, ends_at, active) values (?, 'Tea', '15:00', '16:00', true)",
			prop.ID)
		if err != nil {
			t.Fatal(err)
		}
		_, err = db.Exec(client.Context(),
			"insert into meal_periods (property_id, name, starts_at, ends_at, active) values (?, 'tEa', '16:00', '17:00', true)",
			prop.ID)
		if err == nil {
			t.Fatal("expected unique index violation for case-insensitive duplicate name")
		}
	})
}
