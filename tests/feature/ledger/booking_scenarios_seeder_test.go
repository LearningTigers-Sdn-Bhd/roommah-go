package ledger_test

import (
	"slices"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/actions/onboarding"
	"app/database/seeders"
	"app/models"
	"app/tests"
)

func scenarioStays(t *testing.T, client *laraveltest.Client, propID int64, code string) []models.Stay {
	t.Helper()
	stays, err := db.Select[models.Stay](client.Context(),
		"select * from stays where property_id = ? and notes like ? order by id asc",
		propID, "["+code+"]%",
	)
	if err != nil {
		t.Fatalf("query scenario %s: %v", code, err)
	}
	if len(stays) == 0 {
		t.Fatalf("expected stays for scenario %s, got 0", code)
	}
	return stays
}

func derivedScenarioStatus(stays []models.Stay) string {
	hasConfirmed, hasCheckedIn, hasCheckedOut, hasCancelled, hasNoShow := false, false, false, false, false
	for _, s := range stays {
		switch s.Status {
		case models.StayConfirmed:
			hasConfirmed = true
		case models.StayCheckedIn:
			hasCheckedIn = true
		case models.StayCheckedOut:
			hasCheckedOut = true
		case models.StayCancelled:
			hasCancelled = true
		case models.StayNoShow:
			hasNoShow = true
		}
	}
	switch {
	case hasCheckedIn:
		return "in_house"
	case hasConfirmed:
		return "confirmed"
	case hasCheckedOut || hasNoShow:
		return "completed"
	case hasCancelled:
		return "cancelled"
	default:
		return "unknown"
	}
}

func postedNightsCount(t *testing.T, client *laraveltest.Client, stays []models.Stay) int {
	t.Helper()
	ids := make([]int64, len(stays))
	for i, s := range stays {
		ids[i] = s.ID
	}
	count, err := db.SelectOne[int](client.Context(), `
		select count(*)
		from folio_lines fl
		join stay_nights sn on fl.source_type = 'stay_night' and fl.source_id = sn.id
		where sn.stay_id = any(?) and fl.parent_line_id is null and fl.reversal_of_id is null
	`, ids)
	if err != nil {
		t.Fatalf("count posted nights: %v", err)
	}
	return count
}

func TestBookingScenariosSeederBuildsPropertyAndRollsForwardToToday(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	queuetest.New(client)
	client.TravelTo(time.Date(2026, 12, 9, 4, 0, 0, 0, time.UTC))

	client.Seed("booking-scenarios")

	prop, err := model.Query[models.Property]().WhereEq("name", seeders.BookingScenariosPropertyName).First(client.Context())
	if err != nil {
		t.Fatalf("find seeded property: %v", err)
	}
	if prop.Status != models.PropertyLive {
		t.Fatalf("expected live property, got %s", prop.Status)
	}
	client.AssertDatabaseHas("users", db.Values{"email": "owner@kinabalu-hostel.test", "email_device_check": false})

	units, _ := model.Query[models.Unit]().WhereEq("property_id", prop.ID).Count(client.Context())
	if units != 21 {
		t.Fatalf("expected 21 units, got %d", units)
	}
	beds, _ := db.SelectOne[int](client.Context(), "select count(*) from beds b join units u on u.id = b.unit_id where u.property_id = ?", prop.ID)
	if beds != 6 {
		t.Fatalf("expected 6 beds, got %d", beds)
	}
	planNames, _ := db.Select[string](client.Context(), "select name from rate_plans where property_id = ? order by id", prop.ID)
	wantPlans := []string{"Room Only", "Bed & Breakfast", "Dorm Bed", "Corporate"}
	if !slices.Equal(planNames, wantPlans) {
		t.Fatalf("expected rate plans %v, got %v", wantPlans, planNames)
	}
	stayCount, _ := model.Query[models.Stay]().WhereEq("property_id", prop.ID).Count(client.Context())
	if stayCount != 60 {
		t.Fatalf("expected 60 stays across all scenarios, got %d", stayCount)
	}
	groupCount, _ := model.Query[models.StayGroup]().WhereEq("property_id", prop.ID).Count(client.Context())
	if groupCount != 14 {
		t.Fatalf("expected 14 stay groups (S7 company single, G1-G10, B2-B4), got %d", groupCount)
	}
	closedDates, _ := model.Query[models.BusinessDate]().WhereEq("property_id", prop.ID).WhereEq("status", models.BusinessDateClosed).Count(client.Context())
	if closedDates != seeders.BookingScenariosDaysBack {
		t.Fatalf("expected %d closed business dates, got %d", seeders.BookingScenariosDaysBack, closedDates)
	}
	openDate, err := model.Query[models.BusinessDate]().WhereEq("property_id", prop.ID).WhereEq("status", models.BusinessDateOpen).First(client.Context())
	if err != nil {
		t.Fatalf("find open business date: %v", err)
	}
	today, _ := onboarding.CurrentPropertyLocalDate(client.Context(), prop.ID)
	if openDate.Date != today {
		t.Fatalf("expected open business date %s, got %s", today, openDate.Date)
	}
}

func TestBookingScenariosSeederEveryScenarioReachesExpectedStatusAndAuditPostsOnlySleptNights(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	queuetest.New(client)
	client.TravelTo(time.Date(2026, 12, 9, 4, 0, 0, 0, time.UTC))

	client.Seed("booking-scenarios")

	prop, err := model.Query[models.Property]().WhereEq("name", seeders.BookingScenariosPropertyName).First(client.Context())
	if err != nil {
		t.Fatalf("find property: %v", err)
	}

	expected := map[string]string{
		"S1": "completed", "S2": "confirmed", "S3": "confirmed", "S4": "confirmed",
		"S5": "confirmed", "S6": "confirmed", "S7": "confirmed", "S8": "in_house",
		"S9": "in_house", "S10": "completed", "S11": "in_house", "S12": "confirmed",
		"S13": "confirmed", "S14": "confirmed",
		"G1": "in_house", "G2": "in_house", "G3": "in_house", "G4": "confirmed",
		"G5": "cancelled", "G6": "completed", "G7": "confirmed", "G8": "confirmed",
		"G9": "confirmed", "G10": "confirmed",
		"B1": "in_house", "B2": "in_house", "B3": "confirmed", "B4": "confirmed",
	}
	for code, want := range expected {
		got := derivedScenarioStatus(scenarioStays(t, client, prop.ID, code))
		if got != want {
			t.Errorf("scenario %s: expected %s, got %s", code, want, got)
		}
	}

	g6 := scenarioStays(t, client, prop.ID, "G6")
	g6Statuses := []models.StayStatus{g6[0].Status, g6[1].Status}
	if !slices.Equal(g6Statuses, []models.StayStatus{models.StayCancelled, models.StayNoShow}) {
		t.Errorf("G6 expected [cancelled no_show], got %v", g6Statuses)
	}

	b2 := scenarioStays(t, client, prop.ID, "B2")
	b2Statuses := []models.StayStatus{b2[0].Status, b2[1].Status, b2[2].Status, b2[3].Status}
	wantB2 := []models.StayStatus{models.StayCheckedOut, models.StayCheckedIn, models.StayCheckedIn, models.StayNoShow}
	if !slices.Equal(b2Statuses, wantB2) {
		t.Errorf("B2 expected %v, got %v", wantB2, b2Statuses)
	}

	if got := len(scenarioStays(t, client, prop.ID, "G9")); got != 3 {
		t.Errorf("G9 expected 3 units, got %d", got)
	}

	for code, wantNights := range map[string]int{"S1": 2, "S9": 4, "G6": 0, "S14": 0} {
		if got := postedNightsCount(t, client, scenarioStays(t, client, prop.ID, code)); got != wantNights {
			t.Errorf("posted nights for %s: expected %d, got %d", code, wantNights, got)
		}
	}

	s4Nights, _ := db.Select[string](client.Context(), "select amount::text from stay_nights where stay_id = ? order by date asc", scenarioStays(t, client, prop.ID, "S4")[0].ID)
	if !slices.Equal(s4Nights, []string{"33.33", "33.33", "33.34"}) {
		t.Errorf("S4 override split expected [33.33 33.33 33.34], got %v", s4Nights)
	}
	g2GroupID := *scenarioStays(t, client, prop.ID, "G2")[0].StayGroupID
	laundryOnMaster, _ := db.SelectOne[bool](client.Context(), `
		select exists(
			select 1 from folio_lines fl
			join folios f on f.id = fl.folio_id
			where f.master_stay_group_id = ? and fl.description = 'Laundry bag'
		)
	`, g2GroupID)
	if !laundryOnMaster {
		t.Errorf("expected G2 Laundry bag charge routed to Master folio")
	}
}

func TestBookingScenariosSeederIsIdempotentAndLeavesOtherPropertiesUntouched(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	queuetest.New(client)
	client.TravelTo(time.Date(2026, 12, 9, 4, 0, 0, 0, time.UTC))

	other, err := onboarding.CreateProperty(client.Context(), nil, onboarding.CreatePropertyInput{Name: "Existing Host Property", Prefix: "EX"})
	if err != nil {
		t.Fatalf("create other property: %v", err)
	}

	client.Seed("booking-scenarios")
	client.Seed("booking-scenarios")

	count, _ := model.Query[models.Property]().WhereEq("name", seeders.BookingScenariosPropertyName).Count(client.Context())
	if count != 1 {
		t.Fatalf("expected 1 seeded property, got %d", count)
	}
	otherFresh, err := model.Find[models.Property](client.Context(), other.ID)
	if err != nil || otherFresh.Name != "Existing Host Property" || otherFresh.BusinessDate != date.Today(client.Context()) {
		t.Fatalf("other property was altered: err=%v prop=%+v", err, otherFresh)
	}
	otherStays, _ := model.Query[models.Stay]().WhereEq("property_id", other.ID).Count(client.Context())
	if otherStays != 0 {
		t.Fatalf("expected 0 stays on other property, got %d", otherStays)
	}
}
