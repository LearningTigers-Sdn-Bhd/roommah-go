package channels_test

import (
	"encoding/json"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/model"
	"go.laravel.com/notificationtest"
	"go.laravel.com/queuetest"

	"app/actions/channels"
	"app/models"
	"app/tests"
)

func TestChannexMultiUnitBookingFailsLoudlyWithoutPartialStay(t *testing.T) {
	client := tests.New(t, channexTestEnv())
	_ = queuetest.New(client)
	_ = notificationtest.New(client)
	// No ack route: a failed revision must never be acknowledged at Channex.
	httpclienttest.New(client).PreventStrayRequests()

	prop, _, ut, _, plan := seedChannelPropertyFixture(t, client)
	cp := setupSyncedChannelProperty(t, client, prop, ut, plan)
	ctx := client.Context()

	d1, d3 := prop.BusinessDate.AddDays(1), prop.BusinessDate.AddDays(3)
	room := map[string]any{"room_type_id": "chx-rt-ari", "rate_plan_id": "chx-rp-ari", "amount": "300.00", "occupancy": map[string]any{"adults": 2}}
	raw, _ := json.Marshal(map[string]any{
		"id": "rev-multi-1", "booking_id": "chx-multi-1", "unique_id": "BDC-MULTI",
		"status": "new", "inserted_at": "2026-12-05T09:00:00Z", "currency": prop.Currency,
		"arrival_date": d1.String(), "departure_date": d3.String(), "ota_name": "Booking.com",
		"amount": "600.00", "customer": map[string]any{"name": "Two Unit Guest"},
		"rooms": []map[string]any{room, room},
	})
	rev, _, err := channels.StoreChannelBookingRevision(ctx, prop.ID, cp.ID, raw)
	if err != nil {
		t.Fatal(err)
	}
	if err := channels.ProcessChannexBookingRevision(ctx, rev.ID); err != nil {
		t.Fatal(err)
	}

	failed, _ := model.Find[models.ChannelBookingRevision](ctx, rev.ID)
	if failed.ProcessedAt != nil || failed.StayID != nil || failed.Error == nil || !strings.Contains(*failed.Error, "2 units") {
		t.Fatalf("expected unprocessed revision with a units error, got processed=%v stay=%v err=%v", failed.ProcessedAt, failed.StayID, failed.Error)
	}
	client.AssertDatabaseCount("stays", 0)
	client.AssertDatabaseMissing("guests", db.Values{"name": "Two Unit Guest"})
	client.AssertDatabaseHas("channel_alerts", db.Values{"channel_property_id": cp.ID, "event": "sync_error", "revision_id": "rev-multi-1"})
	client.AssertDatabaseHas("staff_notifications", db.Values{"property_id": prop.ID, "notification_type": "channel_alert"})

	// Processing again (a re-pull) records no second alert.
	if err := channels.ProcessChannexBookingRevision(ctx, rev.ID); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("channel_alerts", 1)
}
