package channels_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/channels"
	"app/actions/inventory"
	"app/database/factories"
	"app/features"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestDormChannelCapabilityStructurePayloadAndNativeDormGuard(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOwner)
	if err := feature.For(&prop).Activate(client.Context(), features.BedRoomTypes); err != nil {
		t.Fatal(err)
	}

	dormType, _ := inventory.CreateUnitType(client.Context(), &prop, &owner, inventory.UnitTypeInput{
		Name: "6-Bed Dorm", SellUnit: models.SellUnitBed, MaxAdults: 1, BaseOccupancy: 1,
	})
	dormUnit, _ := inventory.CreateUnit(client.Context(), &prop, &owner, inventory.UnitInput{UnitTypeID: dormType.ID, Name: "D1"})
	beds, _ := inventory.GenerateBeds(client.Context(), &prop, &owner, inventory.GenerateBedsInput{Count: 6, UnitIDs: []int64{dormUnit.ID}})
	_, _ = inventory.ArchiveBed(client.Context(), &prop, &owner, dormUnit.ID, beds[5].ID)

	bedPlan, _ := inventory.CreateRatePlan(client.Context(), &prop, &owner, inventory.RatePlanInput{
		Name: "Bed rate", PricingBasis: models.PricingPerBed, NightlyRate: numeric.MustParse("45.00"), UnitTypeIDs: []int64{dormType.ID},
	})
	roomPlan, _ := inventory.CreateRatePlan(client.Context(), &prop, &owner, inventory.RatePlanInput{
		Name: "Room rate", PricingBasis: models.PricingPerUnit, NightlyRate: numeric.MustParse("200.00"), UnitTypeIDs: []int64{dormType.ID},
	})
	privateType, _ := inventory.CreateUnitType(client.Context(), &prop, &owner, inventory.UnitTypeInput{Name: "Double", MaxAdults: 2, BaseOccupancy: 2})
	emptyDorm, _ := inventory.CreateUnitType(client.Context(), &prop, &owner, inventory.UnitTypeInput{
		Name: "Empty Dorm", SellUnit: models.SellUnitBed, MaxAdults: 1, BaseOccupancy: 1,
	})

	// Supported dorm + per-bed plan with 5 active beds.
	capOK, err := channels.CheckChannelPairCapability(client.Context(), dormType, bedPlan)
	if err != nil || !capOK.Supported {
		t.Fatalf("expected dorm + per_bed supported, got %+v err=%v", capOK, err)
	}
	counts, _ := inventory.CountActiveUnitsByType(client.Context(), prop.ID)
	if counts[dormType.ID] != 5 {
		t.Fatalf("expected 5 active beds, got %d", counts[dormType.ID])
	}
	rtPayload := channels.ChannelRoomTypePayload(client.Context(), "ext-prop", dormType, counts[dormType.ID])
	if rtPayload.CountOfRooms != 5 || rtPayload.OccAdults != 1 || rtPayload.OccChildren != 0 || rtPayload.DefaultOccupancy != 1 || rtPayload.RoomKind != "room" {
		t.Fatalf("unexpected dorm room type payload: %+v", rtPayload)
	}
	rpPayload, sellMode := channels.ChannelRatePlanPayload(client.Context(), "ext-prop", "ext-rt", prop.Currency, dormType, bedPlan)
	if sellMode != models.SellModePerRoom || len(rpPayload.Options) != 1 || rpPayload.Options[0].Occupancy != 1 || !rpPayload.Options[0].IsPrimary {
		t.Fatalf("unexpected dorm rate plan payload: mode=%s payload=%+v", sellMode, rpPayload)
	}

	// Refusals matching Estatell DormChannelTest.
	r1, _ := channels.CheckChannelPairCapability(client.Context(), dormType, roomPlan)
	if r1.Supported || r1.Detail != "On channels a dorm sells its per-bed plans only." {
		t.Fatalf("unexpected non-per-bed refusal: %+v", r1)
	}
	r2, _ := channels.CheckChannelPairCapability(client.Context(), privateType, bedPlan)
	if r2.Supported || r2.Detail != "A per-bed plan goes on channels with a dorm room type only." {
		t.Fatalf("unexpected private-room per-bed refusal: %+v", r2)
	}
	r3, _ := channels.CheckChannelPairCapability(client.Context(), emptyDorm, bedPlan)
	if r3.Supported || r3.Detail != "This dorm has no active beds." {
		t.Fatalf("unexpected empty dorm refusal: %+v", r3)
	}

	// NativeDorm stays off until verified, whatever platform_settings.default_dorm_strategy says.
	_, _ = db.Exec(client.Context(), "update platform_settings set default_dorm_strategy = 'native_dorm'")
	if err := channels.ValidateDormStrategy(models.DormStrategyNativeDorm); err != channels.ErrNativeDormPending {
		t.Fatalf("expected ErrNativeDormPending, got %v", err)
	}
	if s := channels.ResolveDormStrategy(client.Context(), prop.ID, dormType.ID); s != models.DormStrategyBedAsUnit {
		t.Fatalf("expected BedAsUnit fallback while NativeDorm unverified, got %s", s)
	}
}

func TestDormOTABookingExpandsGuestsIntoBedStaysSplittingAmountsFloorToFirst(t *testing.T) {
	client := tests.New(t)
	prop, dormType, rev, arr, dep := seedDormOTABookingFixture(t, client)

	if err := channels.ProcessChannexBookingRevision(client.Context(), rev.ID); err != nil {
		t.Fatal(err)
	}

	stays, err := model.Query[models.Stay]().WhereEq("property_id", prop.ID).OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(stays) != 4 {
		t.Fatalf("expected 4 bed stays from OTA dorm booking, got %d", len(stays))
	}
	assertDormOTABedStays(t, client, stays)

	avail, _ := inventory.UnitTypeAvailability(client.Context(), prop.ID, []int64{dormType.ID}, arr, dep)
	if inventory.AvailableForStay(avail[dormType.ID]) != 1 {
		t.Fatalf("expected 1 free bed remaining, got %d", inventory.AvailableForStay(avail[dormType.ID]))
	}
}

func seedDormOTABookingFixture(t *testing.T, client *laraveltest.Client) (models.Property, models.UnitType, models.ChannelBookingRevision, date.Date, date.Date) {
	t.Helper()
	prop := client.Create(factories.Property)
	owner := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOwner)
	_ = feature.For(&prop).Activate(client.Context(), features.BedRoomTypes)
	_ = feature.For(&prop).Activate(client.Context(), features.ChannelManager)

	dormType, _ := inventory.CreateUnitType(client.Context(), &prop, &owner, inventory.UnitTypeInput{
		Name: "6-Bed Dorm", SellUnit: models.SellUnitBed, MaxAdults: 1, BaseOccupancy: 1,
	})
	dormUnit, _ := inventory.CreateUnit(client.Context(), &prop, &owner, inventory.UnitInput{UnitTypeID: dormType.ID, Name: "D1"})
	_, _ = inventory.GenerateBeds(client.Context(), &prop, &owner, inventory.GenerateBedsInput{Count: 5, UnitIDs: []int64{dormUnit.ID}})
	bedPlan, _ := inventory.CreateRatePlan(client.Context(), &prop, &owner, inventory.RatePlanInput{
		Name: "Bed rate", PricingBasis: models.PricingPerBed, NightlyRate: numeric.MustParse("45.00"), UnitTypeIDs: []int64{dormType.ID},
	})
	cp := models.ChannelProperty{PropertyID: prop.ID, Provider: "channex", Status: models.ChannelPropertySynced}
	_ = model.Create(client.Context(), &cp)
	rpm := models.ChannelRatePlanMapping{
		PropertyID: prop.ID, ChannelPropertyID: cp.ID, RatePlanID: bedPlan.ID,
		UnitTypeID: dormType.ID, ExternalRatePlanID: "plan-dorm", SellMode: models.SellModePerRoom,
	}
	_ = model.Create(client.Context(), &rpm)

	arr, dep := prop.BusinessDate.AddDays(5), prop.BusinessDate.AddDays(7)
	payload, _ := json.Marshal(map[string]any{
		"id": "rev-dorm-1",
		"attributes": map[string]any{
			"revision_id": "rev-dorm-1", "booking_id": "bk-dorm-1", "unique_id": "HW-9001", "status": "new",
			"currency": prop.Currency, "arrival_date": arr.String(), "departure_date": dep.String(),
			"ota_name": "Hostelworld", "amount": "176.00", "customer": map[string]any{"name": "Ana", "surname": "Lee"},
			"rooms": []map[string]any{
				{
					"room_type_id": "room-dorm", "rate_plan_id": "plan-dorm", "amount": "100.00",
					"days":      map[string]any{arr.String(): "50.00", arr.AddDays(1).String(): "50.00"},
					"guests":    []map[string]any{{"name": "Ana", "surname": "Lee"}, {"name": "Ben", "surname": "Lee"}, {"name": "Cai", "surname": "Lee"}},
					"occupancy": map[string]any{"adults": 2, "children": 1, "infants": 1},
				},
				{
					"room_type_id": "room-dorm", "rate_plan_id": "plan-dorm", "amount": "76.00",
					"occupancy": map[string]any{"adults": 1, "children": 0, "infants": 0},
				},
			},
		},
	})
	rev := models.ChannelBookingRevision{
		PropertyID: prop.ID, ChannelPropertyID: cp.ID, ExternalBookingID: "bk-dorm-1", RevisionID: "rev-dorm-1",
		Kind: models.RevisionNew, RevisionOrder: 1, Payload: string(payload),
	}
	if err := model.Create(client.Context(), &rev); err != nil {
		t.Fatal(err)
	}
	return prop, dormType, rev, arr, dep
}

func assertDormOTABedStays(t *testing.T, client *laraveltest.Client, stays []models.Stay) {
	t.Helper()
	seenBeds := map[int64]bool{}
	var guestNames []string
	var nightMatrix [][]string
	for _, s := range stays {
		if s.Adults != 1 || s.Children != 0 || s.BedID == nil || s.StayGroupID == nil {
			t.Fatalf("unexpected bed stay %+v", s)
		}
		if seenBeds[*s.BedID] {
			t.Fatalf("duplicate bed assignment %d across OTA bed stays", *s.BedID)
		}
		seenBeds[*s.BedID] = true
		g, _ := model.Find[models.Guest](client.Context(), s.GuestID)
		guestNames = append(guestNames, g.Name)
		nights, _ := model.Query[models.StayNight]().WhereEq("stay_id", s.ID).OrderBy("date").Get(client.Context())
		nightMatrix = append(nightMatrix, []string{nights[0].Amount.Round(2).String(), nights[1].Amount.Round(2).String()})
	}
	if !reflect.DeepEqual(guestNames, []string{"Ana Lee", "Ben Lee", "Cai Lee", "Ana Lee"}) {
		t.Fatalf("guest names = %v", guestNames)
	}
	wantNights := [][]string{{"16.67", "16.67"}, {"16.67", "16.67"}, {"16.66", "16.66"}, {"38.00", "38.00"}}
	if !reflect.DeepEqual(nightMatrix, wantNights) {
		t.Fatalf("OTA dorm night matrix = %v, want %v", nightMatrix, wantNights)
	}
}
