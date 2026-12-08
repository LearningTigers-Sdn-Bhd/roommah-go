package owners_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/numeric"

	"app/actions/owners"
	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

type unitPoolFixture struct {
	prop          models.Property
	manager       models.User
	u1            models.Unit
	u2            models.Unit
	uArchAfter    models.Unit
	uCreatedAfter models.Unit
	uArchBefore   models.Unit
	periods       map[int64]models.UnitOwnershipPeriod
	march         date.Date
}

func seedUnitPoolFixture(t *testing.T, client *laraveltest.Client) unitPoolFixture {
	t.Helper()
	ctx := client.Context()
	prop, manager, u1, u2 := fixtures.SeedUnitOwnerWorld(t, client)
	ut := models.UnitType{ID: u1.UnitTypeID}

	uArchAfter := client.Create(factories.Unit.For("property", prop).For("unit_type", ut).State(func(_ *factory.Faker, u *models.Unit) { u.Name = "A-ARCH-AFTER" }))
	uCreatedAfter := client.Create(factories.Unit.For("property", prop).For("unit_type", ut).State(func(_ *factory.Faker, u *models.Unit) { u.Name = "A-CREATED-AFTER" }))
	uArchBefore := client.Create(factories.Unit.For("property", prop).For("unit_type", ut).State(func(_ *factory.Faker, u *models.Unit) { u.Name = "A-ARCH-BEFORE" }))

	o1, err := owners.CreateUnitOwner(ctx, &prop, &manager, owners.UnitOwnerInput{Kind: models.OwnerKindIndividual, Name: "Pool Owner"}, "/owner", "/login")
	if err != nil {
		t.Fatal(err)
	}

	march := date.Date{Year: 2027, Month: 3, Day: 1}
	share := []owners.OwnershipShareInput{{UnitOwnerID: o1.Owner.ID, SharePercent: numeric.MustParse("100.00")}}
	periods := map[int64]models.UnitOwnershipPeriod{}
	for _, u := range []models.Unit{u1, u2, uArchAfter, uCreatedAfter, uArchBefore} {
		periods[u.ID] = mustPeriod(t, client, &prop, &manager, owners.OwnershipPeriodInput{
			UnitID: u.ID, StartsOn: march, ManagementFeePercent: numeric.MustParse("30.00"), Shares: share,
		})
	}

	return unitPoolFixture{
		prop: prop, manager: manager, u1: u1, u2: u2,
		uArchAfter: uArchAfter, uCreatedAfter: uCreatedAfter, uArchBefore: uArchBefore,
		periods: periods, march: march,
	}
}

func applyMarchUnitLifecycles(t *testing.T, ctx context.Context, fx unitPoolFixture) {
	t.Helper()
	loc, err := time.LoadLocation("Asia/Kuala_Lumpur")
	if err != nil {
		t.Fatal(err)
	}
	jan1 := time.Date(2027, 1, 1, 0, 0, 0, 0, loc)
	may10 := time.Date(2027, 5, 10, 12, 0, 0, 0, loc)
	apr1 := time.Date(2027, 4, 1, 0, 0, 0, 0, loc)
	feb28End := time.Date(2027, 2, 28, 23, 59, 0, 0, loc)

	set := func(unitID int64, createdAt time.Time, archivedAt *time.Time) {
		if _, err := db.Exec(ctx, "update units set created_at = ?, archived_at = ? where id = ?", createdAt, archivedAt, unitID); err != nil {
			t.Fatal(err)
		}
	}
	set(fx.u1.ID, jan1, nil)
	set(fx.u2.ID, jan1, nil)
	set(fx.uArchAfter.ID, jan1, &may10)
	set(fx.uCreatedAfter.ID, apr1, nil)
	set(fx.uArchBefore.ID, jan1, &feb28End)
}

func allocateMarchCosts(t *testing.T, ctx context.Context, fx unitPoolFixture, costID int64, wantPool []int64) func(int64) int64 {
	t.Helper()
	mctx, err := owners.PrepareCostMonthContext(ctx, fx.prop.ID, fx.march, models.RevenueBaseBeforeOTA, false)
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(wantPool)
	if !slices.Equal(mctx.Pools[costID], wantPool) {
		t.Fatalf("pool for cost %d: got %v, want %v", costID, mctx.Pools[costID], wantPool)
	}

	windows := map[int64][]owners.PeriodDayWindow{}
	for uid, p := range fx.periods {
		windows[uid] = []owners.PeriodDayWindow{{PeriodID: p.ID, UnitID: uid, HeldDays: 31}}
	}
	alloc := owners.AllocateCostsToPeriods(mctx, windows)
	return func(unitID int64) int64 {
		for _, line := range alloc[fx.periods[unitID].ID] {
			if line.CostID == costID {
				return line.Cents
			}
		}
		return 0
	}
}

func TestAllUnitsCostPoolUsesMonthActiveUnits(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	fx := seedUnitPoolFixture(t, client)

	cost := mustCost(t, client, &fx.prop, &fx.manager, owners.PropertyCostInput{
		Name: "March Shared Wi-Fi", Category: models.CostCatUtilities, Amount: numeric.MustParse("120.00"),
		Recurrence: models.CostMonthly, StartsOn: fx.march, Scope: models.CostScopeAllUnits, Allocation: models.CostAllocEqually,
	})
	applyMarchUnitLifecycles(t, ctx, fx)

	cents := allocateMarchCosts(t, ctx, fx, cost.ID, []int64{fx.u1.ID, fx.u2.ID, fx.uArchAfter.ID})
	for name, tc := range map[string]struct{ id, want int64 }{
		"active u1":      {fx.u1.ID, 4000},
		"active u2":      {fx.u2.ID, 4000},
		"archived after": {fx.uArchAfter.ID, 4000},
		"created after":  {fx.uCreatedAfter.ID, 0},
		"archived prior": {fx.uArchBefore.ID, 0},
	} {
		if got := cents(tc.id); got != tc.want {
			t.Errorf("%s: got %d cents, want %d", name, got, tc.want)
		}
	}
}

func TestChosenUnitsCostPoolUsesMonthActiveUnits(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	fx := seedUnitPoolFixture(t, client)

	cost := mustCost(t, client, &fx.prop, &fx.manager, owners.PropertyCostInput{
		Name: "March Chosen Cleaning", Category: models.CostCatCleaning, Amount: numeric.MustParse("90.00"),
		Recurrence: models.CostOnce, StartsOn: date.Date{Year: 2027, Month: 3, Day: 15},
		Scope: models.CostScopeChosenUnits, Allocation: models.CostAllocEqually,
		UnitIDs: []int64{fx.u1.ID, fx.uArchAfter.ID, fx.uCreatedAfter.ID, fx.uArchBefore.ID},
	})
	applyMarchUnitLifecycles(t, ctx, fx)

	cents := allocateMarchCosts(t, ctx, fx, cost.ID, []int64{fx.u1.ID, fx.uArchAfter.ID})
	for name, tc := range map[string]struct{ id, want int64 }{
		"active u1":      {fx.u1.ID, 4500},
		"archived after": {fx.uArchAfter.ID, 4500},
		"created after":  {fx.uCreatedAfter.ID, 0},
		"archived prior": {fx.uArchBefore.ID, 0},
	} {
		if got := cents(tc.id); got != tc.want {
			t.Errorf("%s: got %d cents, want %d", name, got, tc.want)
		}
	}
}
