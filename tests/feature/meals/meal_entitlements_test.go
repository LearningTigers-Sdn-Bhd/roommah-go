package meals_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"go.laravel.com/date"

	"app/actions/core"
	"app/models"
)

func d(year, month, day int) date.Date {
	return date.Date{Year: year, Month: time.Month(month), Day: day}
}

func mealInc(periodID int64, startsAt string, start models.InclusionStart, end models.InclusionEnd, endsAt string) models.MealInclusion {
	if endsAt == "" {
		endsAt = "23:00"
	}
	return models.MealInclusion{
		MealPeriodID:       periodID,
		MealPeriodStartsAt: startsAt,
		MealPeriodEndsAt:   endsAt,
		StartsOn:           start,
		EndsOn:             end,
	}
}

func breakfastInc() models.MealInclusion {
	return mealInc(1, "07:00", models.InclusionStartDayAfterArrival, models.InclusionEndDepartureDay, "10:00")
}

func lunchInc() models.MealInclusion {
	return mealInc(2, "12:00", models.InclusionStartArrivalDay, models.InclusionEndDepartureDay, "14:30")
}

func dinnerInc() models.MealInclusion {
	return mealInc(3, "19:00", models.InclusionStartArrivalDay, models.InclusionEndNightBeforeDeparture, "22:00")
}

func formatEntitlements(rows []core.MealEntitlement) []string {
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = fmt.Sprintf("%s #%d x%d", r.Date.String(), r.MealPeriodID, r.Guests)
	}
	return out
}

func TestInclusionWindowEnums(t *testing.T) {
	arrival := d(2026, 10, 1)
	departure := d(2026, 10, 3)

	if models.InclusionStartArrivalDay.FirstDate(arrival) != d(2026, 10, 1) ||
		models.InclusionStartDayAfterArrival.FirstDate(arrival) != d(2026, 10, 2) ||
		models.InclusionEndDepartureDay.LastDate(departure) != d(2026, 10, 3) ||
		models.InclusionEndNightBeforeDeparture.LastDate(departure) != d(2026, 10, 2) {
		t.Fatal("unexpected inclusion window boundary dates")
	}
	if models.InclusionStartDayAfterArrival.Label() != "Day after arrival" ||
		models.InclusionEndNightBeforeDeparture.Label() != "Night before departure" {
		t.Fatal("unexpected inclusion window labels")
	}
	startOpts := models.InclusionStartOptions()
	if len(startOpts) != 2 || startOpts[0].Value != "arrival_day" || startOpts[1].Value != "day_after_arrival" {
		t.Fatalf("unexpected start options: %+v", startOpts)
	}
	endOpts := models.InclusionEndOptions()
	if len(endOpts) != 2 || endOpts[0].Value != "departure_day" || endOpts[1].Value != "night_before_departure" {
		t.Fatalf("unexpected end options: %+v", endOpts)
	}
}

func TestResolveMealEntitlementsCoreWindows(t *testing.T) {
	// Breakfast and dinner over 2 nights sort by date then meal time.
	got := formatEntitlements(core.ResolveMealEntitlements(d(2026, 10, 1), d(2026, 10, 3), 2, []models.MealInclusion{dinnerInc(), breakfastInc()}, nil, nil))
	want := []string{"2026-10-01 #3 x2", "2026-10-02 #1 x2", "2026-10-02 #3 x2", "2026-10-03 #1 x2"}
	if !slices.Equal(got, want) {
		t.Fatalf("2-night stay: got %v, want %v", got, want)
	}

	// One-night stay gets dinner on arrival and breakfast on departure.
	got = formatEntitlements(core.ResolveMealEntitlements(d(2026, 10, 1), d(2026, 10, 2), 1, []models.MealInclusion{breakfastInc(), dinnerInc()}, nil, nil))
	want = []string{"2026-10-01 #3 x1", "2026-10-02 #1 x1"}
	if !slices.Equal(got, want) {
		t.Fatalf("1-night stay: got %v, want %v", got, want)
	}

	// Same-day booking with only dinner serves nothing.
	if got := core.ResolveMealEntitlements(d(2026, 10, 1), d(2026, 10, 1), 2, []models.MealInclusion{dinnerInc()}, nil, nil); len(got) != 0 {
		t.Fatalf("same-day dinner: expected empty, got %v", got)
	}

	// Full board with Hi-tea lists every period in meal order.
	lunchMid := mealInc(2, "12:00", models.InclusionStartDayAfterArrival, models.InclusionEndNightBeforeDeparture, "14:30")
	hiTea := mealInc(9, "15:30", models.InclusionStartArrivalDay, models.InclusionEndDepartureDay, "17:00")
	got = formatEntitlements(core.ResolveMealEntitlements(d(2026, 10, 1), d(2026, 10, 3), 3, []models.MealInclusion{dinnerInc(), hiTea, lunchMid, breakfastInc()}, nil, nil))
	want = []string{
		"2026-10-01 #9 x3",
		"2026-10-01 #3 x3",
		"2026-10-02 #1 x3",
		"2026-10-02 #2 x3",
		"2026-10-02 #9 x3",
		"2026-10-02 #3 x3",
		"2026-10-03 #1 x3",
		"2026-10-03 #9 x3",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("full board + hi-tea: got %v, want %v", got, want)
	}

	// Two inclusions for one period merge dates and never double-count.
	earlyBreakfast := mealInc(1, "07:00", models.InclusionStartArrivalDay, models.InclusionEndNightBeforeDeparture, "10:00")
	got = formatEntitlements(core.ResolveMealEntitlements(d(2026, 10, 1), d(2026, 10, 3), 2, []models.MealInclusion{earlyBreakfast, breakfastInc()}, nil, nil))
	want = []string{"2026-10-01 #1 x2", "2026-10-02 #1 x2", "2026-10-03 #1 x2"}
	if !slices.Equal(got, want) {
		t.Fatalf("deduplicated breakfast: got %v, want %v", got, want)
	}

	// Every guest counts; zero guests, empty inclusions, and backwards window return empty.
	got = formatEntitlements(core.ResolveMealEntitlements(d(2026, 10, 1), d(2026, 10, 2), 5, []models.MealInclusion{dinnerInc()}, nil, nil))
	if !slices.Equal(got, []string{"2026-10-01 #3 x5"}) {
		t.Fatalf("5 guests dinner: got %v", got)
	}
	if len(core.ResolveMealEntitlements(d(2026, 10, 1), d(2026, 10, 3), 0, []models.MealInclusion{breakfastInc()}, nil, nil)) != 0 {
		t.Fatal("expected empty for 0 guests")
	}
	if len(core.ResolveMealEntitlements(d(2026, 10, 1), d(2026, 10, 3), 2, nil, nil, nil)) != 0 {
		t.Fatal("expected empty for no inclusions")
	}
	backwards := mealInc(4, "10:30", models.InclusionStartDayAfterArrival, models.InclusionEndNightBeforeDeparture, "11:30")
	if len(core.ResolveMealEntitlements(d(2026, 10, 1), d(2026, 10, 2), 2, []models.MealInclusion{backwards}, nil, nil)) != 0 {
		t.Fatal("expected empty for backwards window")
	}
}

func TestResolveMealEntitlementsTimeTrimming(t *testing.T) {
	// Arrival before meal ends keeps it; arrival at its end drops it.
	got := formatEntitlements(core.ResolveMealEntitlements(d(2026, 10, 1), d(2026, 10, 2), 1, []models.MealInclusion{lunchInc()}, new("12:45:00"), new("23:00:00")))
	if !slices.Equal(got, []string{"2026-10-01 #2 x1", "2026-10-02 #2 x1"}) {
		t.Fatalf("arrival 12:45: got %v", got)
	}
	got = formatEntitlements(core.ResolveMealEntitlements(d(2026, 10, 1), d(2026, 10, 2), 1, []models.MealInclusion{lunchInc()}, new("14:30:00"), new("23:00:00")))
	if !slices.Equal(got, []string{"2026-10-02 #2 x1"}) {
		t.Fatalf("arrival 14:30: got %v", got)
	}

	// Departure after meal starts keeps it; departure at its start drops it.
	got = formatEntitlements(core.ResolveMealEntitlements(d(2026, 10, 1), d(2026, 10, 2), 1, []models.MealInclusion{lunchInc()}, new("08:00:00"), new("12:30:00")))
	if !slices.Equal(got, []string{"2026-10-01 #2 x1", "2026-10-02 #2 x1"}) {
		t.Fatalf("departure 12:30: got %v", got)
	}
	got = formatEntitlements(core.ResolveMealEntitlements(d(2026, 10, 1), d(2026, 10, 2), 1, []models.MealInclusion{lunchInc()}, new("08:00:00"), new("12:00:00")))
	if !slices.Equal(got, []string{"2026-10-01 #2 x1"}) {
		t.Fatalf("departure 12:00: got %v", got)
	}

	// Times never trim middle days and never add a meal outside inclusion window.
	got = formatEntitlements(core.ResolveMealEntitlements(d(2026, 10, 1), d(2026, 10, 4), 1, []models.MealInclusion{lunchInc()}, new("14:30:00"), new("12:00:00")))
	if !slices.Equal(got, []string{"2026-10-02 #2 x1", "2026-10-03 #2 x1"}) {
		t.Fatalf("middle days: got %v", got)
	}
	got = formatEntitlements(core.ResolveMealEntitlements(d(2026, 10, 1), d(2026, 10, 2), 1, []models.MealInclusion{dinnerInc()}, new("03:00:00"), new("23:00:00")))
	if !slices.Equal(got, []string{"2026-10-01 #3 x1"}) {
		t.Fatalf("times never add dinner on departure: got %v", got)
	}

	// Same-day stay applies both rules to its one date.
	got = formatEntitlements(core.ResolveMealEntitlements(d(2026, 10, 1), d(2026, 10, 1), 1, []models.MealInclusion{lunchInc()}, new("10:00:00"), new("13:00:00")))
	if !slices.Equal(got, []string{"2026-10-01 #2 x1"}) {
		t.Fatalf("same-day inside lunch: got %v", got)
	}
	if len(core.ResolveMealEntitlements(d(2026, 10, 1), d(2026, 10, 1), 1, []models.MealInclusion{lunchInc()}, new("10:00:00"), new("12:00:00"))) != 0 {
		t.Fatal("expected empty when departing at lunch start")
	}
	if len(core.ResolveMealEntitlements(d(2026, 10, 1), d(2026, 10, 1), 1, []models.MealInclusion{lunchInc()}, new("15:00:00"), new("16:00:00"))) != 0 {
		t.Fatal("expected empty when arriving after lunch ends")
	}
}

func TestMealPlanLabelOrderingAndDeduplication(t *testing.T) {
	label := core.MealPlanLabel([]models.MealPeriod{
		{ID: 3, Name: "Dinner", StartsAt: "19:00"},
		{ID: 1, Name: "Breakfast", StartsAt: "07:00"},
		{ID: 1, Name: "Breakfast", StartsAt: "07:00"},
		{ID: 2, Name: "Lunch", StartsAt: "12:00"},
	})
	if label != "Breakfast, Lunch, Dinner" {
		t.Fatalf("unexpected meal plan label: %q", label)
	}
	if core.MealPlanLabel(nil) != "" {
		t.Fatal("expected empty label for no periods")
	}
}
