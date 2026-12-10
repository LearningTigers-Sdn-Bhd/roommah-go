package facilities_test

import (
	"net/http"
	"testing"

	"go.laravel.com/feature"

	"app/actions/ledger"
	"app/actions/operations"
	"app/actions/reports"
	"app/features"
	"app/models"
	"app/tests/fixtures"
)

func TestGuidesAndBoatsSettingsAndDelete(t *testing.T) {
	w := newWorld(t)
	ctx := w.client.Context()
	guidesBase := "/p/" + w.prop.Code + "/settings/activities/guides"
	boatsBase := "/p/" + w.prop.Code + "/settings/activities/boats"

	guideID, err := ledger.SaveFacilityCrew(ctx, w.prop, w.owner, ledger.GuidesTable, 0, ledger.CrewInput{
		Name: "Jamil", Phone: new("+60111222333"), Active: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	boatID, err := ledger.SaveFacilityCrew(ctx, w.prop, w.owner, ledger.BoatsTable, 0, ledger.CrewInput{
		Name: "Kingfisher", Seats: new(10), Active: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	w.client.ActingAs(w.owner).Get(guidesBase).AssertOK()
	w.client.ActingAs(w.owner).Get(boatsBase).AssertOK()
	w.client.ActingAs(w.owner).PostJSON(guidesBase, map[string]any{"name": "jamil", "active": true}).AssertInvalid("name")
	w.client.ActingAs(w.owner).PostJSON(guidesBase, map[string]any{"name": "Rosli", "active": true}).AssertRedirect(guidesBase)
	w.client.ActingAs(w.owner).PostJSON(boatsBase, map[string]any{"name": "Hornbill", "seats": 8, "active": true}).AssertRedirect(boatsBase)
	w.client.ActingAs(w.owner).PostJSON(boatsBase, map[string]any{"name": "Otter", "seats": 0, "active": true}).AssertInvalid("seats")

	safari := w.facility("River Safari", models.FacilityByPerson, 12, models.RateBasisEach, "120.00", func(in *ledger.FacilityInput) {
		in.Kind, in.NeedsGuide, in.NeedsBoat = models.FacilityKindActivity, true, true
	})
	_, _ = ledger.AddFacilitySessions(ctx, w.prop, w.owner, safari.ID, "06:00", "08:00", 0)
	_ = ledger.AssignFacilitySlotCrew(ctx, w.prop, w.owner, safari.ID, ledger.SlotCrewInput{
		Date: day("2026-10-14"), StartsAt: "06:00", EndsAt: "08:00", GuideID: &guideID, BoatID: &boatID,
	})
	w.refusal(ledger.DeleteFacilityCrew(ctx, w.prop, w.owner, ledger.GuidesTable, guideID), "crew_in_use")
	w.refusal(ledger.DeleteFacilityCrew(ctx, w.prop, w.owner, ledger.BoatsTable, boatID), "crew_in_use")

	_ = ledger.AssignFacilitySlotCrew(ctx, w.prop, w.owner, safari.ID, ledger.SlotCrewInput{Date: day("2026-10-14"), StartsAt: "06:00", EndsAt: "08:00"})
	_ = ledger.AssignFacilitySlotCrew(ctx, w.prop, w.owner, safari.ID, ledger.SlotCrewInput{
		Date: day("2026-10-10"), StartsAt: "06:00", EndsAt: "08:00", GuideID: &guideID, BoatID: &boatID,
	})
	w.client.ActingAs(w.owner).Delete(guidesBase + "/" + itoa(guideID)).AssertRedirect(guidesBase)
	w.client.ActingAs(w.owner).Delete(boatsBase + "/" + itoa(boatID)).AssertRedirect(boatsBase)
	w.client.ActingAs(w.owner).PostJSON(guidesBase, map[string]any{"name": "Jamil", "active": true}).AssertRedirect(guidesBase)
}

func TestGuidesAndBoatsPermissionsAndScope(t *testing.T) {
	w := newWorld(t)
	ctx := w.client.Context()
	guidesBase := "/p/" + w.prop.Code + "/settings/activities/guides"

	otherFx := fixtures.CreateStayFixture(w.client)
	otherGuide, err := ledger.SaveFacilityCrew(ctx, &otherFx.Prop, &otherFx.User, ledger.GuidesTable, 0, ledger.CrewInput{Name: "Other", Active: true})
	if err != nil {
		t.Fatal(err)
	}
	w.client.ActingAs(w.owner).Delete(guidesBase + "/" + itoa(otherGuide)).AssertNotFound()
	cleaner := w.staff(models.RoleCleaning)
	w.client.ActingAs(&cleaner).Get(guidesBase).AssertStatus(http.StatusForbidden)
	if err := feature.For(w.prop).Deactivate(ctx, features.Facilities); err != nil {
		t.Fatal(err)
	}
	w.client.ActingAs(w.owner).Get(guidesBase).AssertNotFound()
	w.client.ActingAs(w.owner).Get("/p/" + w.prop.Code + "/activities").AssertNotFound()
}

func TestActivityRunSheetAndCrewAssignment(t *testing.T) {
	w := newWorld(t)
	ctx := w.client.Context()
	safari := w.facility("River Safari", models.FacilityByPerson, 12, models.RateBasisEach, "120.00", func(in *ledger.FacilityInput) {
		in.Kind, in.NeedsGuide, in.NeedsBoat = models.FacilityKindActivity, true, true
	})
	_, _ = ledger.AddFacilitySessions(ctx, w.prop, w.owner, safari.ID, "06:00", "08:00", 0)
	_, _ = ledger.AddFacilitySessions(ctx, w.prop, w.owner, safari.ID, "16:00", "18:00", 0)
	walk := w.facility("Night Walk", models.FacilityByPerson, 20, models.RateBasisEach, "80.00", func(in *ledger.FacilityInput) {
		in.Kind = models.FacilityKindActivity
	})
	onsen := w.facility("Public onsen", models.FacilityByPerson, 25, models.RateBasisEach, "60.00", func(in *ledger.FacilityInput) {
		in.Kind = models.FacilityKindFacility
	})
	guideID, _ := ledger.SaveFacilityCrew(ctx, w.prop, w.owner, ledger.GuidesTable, 0, ledger.CrewInput{Name: "Jamil", Active: true})
	boatID, _ := ledger.SaveFacilityCrew(ctx, w.prop, w.owner, ledger.BoatsTable, 0, ledger.CrewInput{Name: "Kingfisher", Seats: new(10), Active: true})
	offBoatID, _ := ledger.SaveFacilityCrew(ctx, w.prop, w.owner, ledger.BoatsTable, 0, ledger.CrewInput{Name: "Drydock", Active: false})

	ev := w.event("Borneo Trails", models.EventConfirmed, "2026-10-15", "2026-10-15")
	held := w.event("Hold", models.EventTentative, "2026-10-15", "2026-10-15")
	w.mustBookEvent(ev, input(safari, on("2026-10-15", at("06:00", "08:00", 8))))
	w.mustBookEvent(held, input(safari, on("2026-10-15", at("06:00", "08:00", 3))))
	cancelled := w.mustBookEvent(ev, input(safari, on("2026-10-15", at("06:00", "08:00", 4))))
	_, _ = ledger.CancelFacilityBooking(ctx, w.prop, w.owner, cancelled.ID)
	w.mustBookEvent(ev, input(walk, on("2026-10-15", at("20:00", "22:00", 4))))
	w.mustBookEvent(ev, input(onsen, on("2026-10-15", at("17:00", "18:00", 2))))

	sheet, err := operations.BuildActivityRunSheet(ctx, w.prop, day("2026-10-15"))
	if err != nil || len(sheet.Slots) != 3 {
		t.Fatalf("slots = %+v %v", sheet.Slots, err)
	}
	if sheet.Slots[0].Booked != 11 || !sheet.Slots[0].IsSession || sheet.Slots[1].Booked != 0 || sheet.Slots[2].Facility != "Night Walk" || sheet.Slots[2].IsSession {
		t.Fatalf("run sheet rows = %+v", sheet.Slots)
	}

	crewURL := "/p/" + w.prop.Code + "/activities/" + itoa(safari.ID) + "/crew"
	payload := map[string]any{"date": "2026-10-15", "starts_at": "06:00", "ends_at": "08:00", "facility_guide_id": guideID, "facility_boat_id": boatID}
	w.client.ActingAs(w.owner).PutJSON(crewURL, payload).AssertRedirect("/p/" + w.prop.Code + "/activities?view=day&date=2026-10-15")
	w.client.ActingAs(w.owner).PutJSON(crewURL, payload).AssertRedirect("/p/" + w.prop.Code + "/activities?view=day&date=2026-10-15")
	if n := w.count("select count(*) from activity_logs where property_id = ? and event = 'facility.slot_crew_assigned'", w.prop.ID); n != 1 {
		t.Fatalf("crew assign logs = %d, want 1", n)
	}

	rep, _ := reports.Find(reports.FacilityBookingsKey)
	res, err := reports.Build(ctx, w.prop, rep, reports.Filters{From: day("2026-10-15"), To: day("2026-10-15")})
	if err != nil || res.Sections[0].Title != "River Safari · 15 Oct · 06:00–08:00 · Guide: Jamil · Boat: Kingfisher" {
		t.Fatalf("report section title = %q %v", res.Sections[0].Title, err)
	}

	w.client.ActingAs(w.owner).PutJSON(crewURL, map[string]any{"date": "2026-10-15", "starts_at": "06:00", "ends_at": "08:00"}).AssertRedirect("/p/" + w.prop.Code + "/activities?view=day&date=2026-10-15")
	if n := w.count("select count(*) from facility_slot_crews where property_id = ?", w.prop.ID); n != 0 {
		t.Fatalf("crew row not deleted: %d", n)
	}

	w.refusal(ledger.AssignFacilitySlotCrew(ctx, w.prop, w.owner, safari.ID, ledger.SlotCrewInput{
		Date: day("2026-10-15"), StartsAt: "06:00", EndsAt: "08:00", BoatID: &offBoatID,
	}), "boat_not_found")
	w.refusal(ledger.AssignFacilitySlotCrew(ctx, w.prop, w.owner, safari.ID, ledger.SlotCrewInput{
		Date: day("2026-10-15"), StartsAt: "09:00", EndsAt: "10:00", GuideID: &guideID,
	}), "no_slot")
	w.refusal(ledger.AssignFacilitySlotCrew(ctx, w.prop, w.owner, onsen.ID, ledger.SlotCrewInput{
		Date: day("2026-10-15"), StartsAt: "17:00", EndsAt: "18:00", GuideID: &guideID,
	}), "no_slot")
	w.client.ActingAs(w.owner).Get("/p/" + w.prop.Code + "/activities?date=2026-10-15").AssertOK()
}

func TestActivityWeekBoardRunsMondayToSunday(t *testing.T) {
	w := newWorld(t)
	ctx := w.client.Context()
	walk := w.facility("Night Walk", models.FacilityByPerson, 20, models.RateBasisEach, "80.00", func(in *ledger.FacilityInput) {
		in.Kind, in.NeedsGuide = models.FacilityKindActivity, true
	})
	if _, err := ledger.AddFacilitySessions(ctx, w.prop, w.owner, walk.ID, "20:00", "22:00", 0); err != nil {
		t.Fatal(err)
	}
	ev := w.event("Borneo Trails", models.EventConfirmed, "2026-10-15", "2026-10-19")
	w.mustBookEvent(ev, input(walk, on("2026-10-18", at("20:00", "22:00", 4))))
	w.mustBookEvent(ev, input(walk, on("2026-10-19", at("20:00", "22:00", 3))))
	guideID, err := ledger.SaveFacilityCrew(ctx, w.prop, w.owner, ledger.GuidesTable, 0, ledger.CrewInput{Name: "Jamil", Active: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := ledger.AssignFacilitySlotCrew(ctx, w.prop, w.owner, walk.ID, ledger.SlotCrewInput{
		Date: day("2026-10-18"), StartsAt: "20:00", EndsAt: "22:00", GuideID: &guideID,
	}); err != nil {
		t.Fatal(err)
	}
	// 18 October 2026 is a Sunday, the last day of its week.
	week, err := operations.BuildActivityWeek(ctx, w.prop, day("2026-10-18"))
	if err != nil || week.From != "2026-10-12" || week.To != "2026-10-18" || len(week.Slots) != 7 {
		t.Fatalf("week = %+v %v", week, err)
	}
	if last := week.Slots[6]; last.Date != "2026-10-18" || last.Booked != 4 || last.GuideName != "Jamil" || week.Slots[5].Booked != 0 || week.Slots[5].GuideID != nil {
		t.Fatalf("slots = %+v", week.Slots)
	}
	url := "/p/" + w.prop.Code + "/activities"
	w.client.ActingAs(w.owner).Get(url+"?date=2026-10-18").AssertInertia("Operations/Activities").AssertProp("view", "week")
	w.client.ActingAs(w.owner).Get(url+"?view=day&date=2026-10-18").AssertInertia("Operations/Activities").AssertProp("view", "day")
}
