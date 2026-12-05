package channels_test

import (
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/queuetest"

	"app/actions/channels"
	"app/actions/inventory"
	"app/jobs"
	"app/models"
	"app/tests"
)

func setupSyncedChannelProperty(t *testing.T, client *laraveltest.Client, prop models.Property, ut models.UnitType, plan models.RatePlan) models.ChannelProperty {
	t.Helper()
	ctx := client.Context()
	cp, err := channels.GetOrCreateChannelProperty(ctx, &prop)
	if err != nil {
		t.Fatal(err)
	}
	now := date.Now(ctx)
	extProp := "chx-prop-ari"
	cp.ExternalPropertyID = &extProp
	cp.Status = models.ChannelPropertySynced
	cp.StructureSyncedAt = &now
	if err := model.Save(ctx, &cp); err != nil {
		t.Fatal(err)
	}
	utm := models.ChannelUnitTypeMapping{PropertyID: prop.ID, ChannelPropertyID: cp.ID, UnitTypeID: ut.ID, ExternalRoomTypeID: "chx-rt-ari"}
	if err := model.Create(ctx, &utm); err != nil {
		t.Fatal(err)
	}
	rpm := models.ChannelRatePlanMapping{
		PropertyID: prop.ID, ChannelPropertyID: cp.ID, RatePlanID: plan.ID,
		UnitTypeID: ut.ID, ExternalRatePlanID: "chx-rp-ari", SellMode: models.SellModePerRoom,
	}
	if err := model.Create(ctx, &rpm); err != nil {
		t.Fatal(err)
	}
	return cp
}

func TestChannexARICoalescedPushOnRateBlockAndStayChanges(t *testing.T) {
	client := tests.New(t, channexTestEnv())
	queued := queuetest.New(client)
	httpFake := httpclienttest.New(client).PreventStrayRequests().
		Respond("channex.fake.test/api/v1/availability", httpclienttest.JSON(map[string]any{
			"meta": map[string]any{"task_id": "task-avail-1"},
		})).
		Respond("channex.fake.test/api/v1/restrictions", httpclienttest.JSON(map[string]any{
			"meta": map[string]any{"task_id": "task-rest-1"},
		}))

	prop, owner, ut, unit, plan := seedChannelPropertyFixture(t, client)
	cp := setupSyncedChannelProperty(t, client, prop, ut, plan)
	ctx := client.Context()

	// Update daily rates + restrictions for 3 consecutive days (including a 0-price day -> stop_sell) and create a unit block.
	d1 := prop.BusinessDate.AddDays(1)
	d2 := prop.BusinessDate.AddDays(2)
	d3 := prop.BusinessDate.AddDays(3)
	minStay := 2
	zero := numeric.MustParse("0.00")
	p250 := numeric.MustParse("250.00")

	if err := inventory.SaveDailyRates(ctx, &prop, &owner, plan.ID, ut.ID, []inventory.DailyRateEntry{
		{Date: d1, Amount: &p250, MinStay: &minStay},
		{Date: d2, Amount: &p250, MinStay: &minStay},
		{Date: d3, Amount: &zero},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := inventory.CreateUnitBlock(ctx, &prop, &owner, inventory.UnitBlockInput{
		UnitID: unit.ID, Reason: models.BlockMaintenance, StartsOn: d1, EndsOn: d2,
	}); err != nil {
		t.Fatal(err)
	}

	queued.AssertPushed(func(j queuetest.Job[jobs.FlushChannelARI]) bool { return j.Job.ChannelPropertyID == cp.ID })

	// One flush sends at most 1 POST /availability and 1 POST /restrictions with coalesced ranges.
	res, err := channels.FlushChannelARI(ctx, cp.ID)
	if err != nil {
		t.Fatalf("flush ARI: %v", err)
	}
	if res.AvailabilityTask != "task-avail-1" || res.RestrictionsTask != "task-rest-1" {
		t.Fatalf("expected task IDs recorded, got %+v", res)
	}
	// d1+d2 have identical availability (0) -> 1 compressed span.
	if res.AvailabilitySpans != 1 {
		t.Fatalf("expected 1 coalesced availability span for d1..d2, got %d", res.AvailabilitySpans)
	}
	// d1+d2 share rate 250 + minStay 2, d3 has stop_sell -> 2 compressed spans.
	if res.RestrictionSpans != 2 {
		t.Fatalf("expected 2 compressed restriction spans, got %d", res.RestrictionSpans)
	}
	httpFake.AssertSentCount(2)

	unsent, _ := model.Query[models.ChannelARIChange]().WhereEq("channel_property_id", cp.ID).WhereNull("sent_at").Count(ctx)
	if unsent != 0 {
		t.Fatalf("expected all ARI rows marked sent, %d left", unsent)
	}
}

func TestChannexARIRateLimit429PausesWithoutDroppingChanges(t *testing.T) {
	client := tests.New(t, channexTestEnv())
	_ = queuetest.New(client)
	httpclienttest.New(client).PreventStrayRequests().
		Respond("channex.fake.test/api/v1/availability", httpclienttest.Status(429).WithHeader("Retry-After", "90"))

	prop, owner, ut, unit, plan := seedChannelPropertyFixture(t, client)
	cp := setupSyncedChannelProperty(t, client, prop, ut, plan)
	ctx := client.Context()

	d1 := prop.BusinessDate.AddDays(1)
	if _, err := inventory.CreateUnitBlock(ctx, &prop, &owner, inventory.UnitBlockInput{
		UnitID: unit.ID, Reason: models.BlockOwnerUse, StartsOn: d1, EndsOn: d1,
	}); err != nil {
		t.Fatal(err)
	}

	if _, err := channels.FlushChannelARI(ctx, cp.ID); err == nil {
		t.Fatal("expected 429 error from FlushChannelARI")
	}

	// Outbox row is NEVER dropped (sent_at still null, attempts incremented) and property is paused.
	updatedCP, _ := model.Find[models.ChannelProperty](ctx, cp.ID)
	if updatedCP.Status != models.ChannelPropertyPaused || updatedCP.PausedUntil == nil {
		t.Fatalf("expected channel property paused with paused_until, got %+v", updatedCP)
	}
	client.AssertDatabaseHas("channel_ari_changes", db.Values{"channel_property_id": cp.ID, "attempts": 1})
	unsent, _ := model.Query[models.ChannelARIChange]().WhereEq("channel_property_id", cp.ID).WhereNull("sent_at").Count(ctx)
	if unsent != 1 {
		t.Fatalf("expected unsent ARI row preserved, got %d", unsent)
	}
}
