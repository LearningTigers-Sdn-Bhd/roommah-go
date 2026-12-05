package channels_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/notificationtest"
	"go.laravel.com/numeric"
	"go.laravel.com/queuetest"
	"go.laravel.com/webtest"

	"app/actions/channels"
	"app/actions/ledger"
	"app/jobs"
	"app/models"
	"app/tests"
)

func signChannexWebhook(ts int64, raw []byte, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(fmt.Sprintf("%d.", ts)))
	_, _ = mac.Write(raw)
	return hex.EncodeToString(mac.Sum(nil))
}

func postSignedChannexWebhook(client *laraveltest.Client, body map[string]any, secret string, ts int64) *webtest.Response {
	raw, _ := json.Marshal(body)
	sig := signChannexWebhook(ts, raw, secret)
	return client.
		WithHeader("X-Hmac-Timestamp", fmt.Sprint(ts)).
		WithHeader("X-Hmac-Signature-256", sig).
		PostJSON("/api/webhooks/channex", json.RawMessage(raw))
}

func makeChannexRevisionPayload(revID, bookingID, status, insertedAt, currency, ota, amount string, d1, d2 date.Date, days map[string]any) map[string]any {
	return map[string]any{
		"id": revID, "booking_id": bookingID, "unique_id": "OTA-" + bookingID,
		"status": status, "inserted_at": insertedAt, "currency": currency,
		"arrival_date": d1.String(), "departure_date": d2.String(), "ota_name": ota,
		"amount": amount, "customer": map[string]any{"name": "Lim Wei", "mail": "lim@example.test"},
		"rooms": []map[string]any{{
			"room_type_id": "chx-rt-ari", "rate_plan_id": "chx-rp-ari",
			"amount": amount, "occupancy": map[string]any{"adults": 2}, "days": days,
		}},
	}
}

func TestChannexWebhookHMACVerificationAndReplayIdempotency(t *testing.T) {
	client := tests.New(t, channexTestEnv())
	queued := queuetest.New(client)
	httpclienttest.New(client).PreventStrayRequests().
		Respond("channex.fake.test/api/v1/booking_revisions/*/ack", httpclienttest.JSON(map[string]any{"meta": map[string]any{"message": "ok"}}))

	prop, _, ut, _, plan := seedChannelPropertyFixture(t, client)
	cp := setupSyncedChannelProperty(t, client, prop, ut, plan)
	ctx := client.Context()
	now := date.Now(ctx).Unix()

	d1, d3 := prop.BusinessDate.AddDays(1), prop.BusinessDate.AddDays(3)
	payload := makeChannexRevisionPayload("rev-new-1", "chx-bk-1", "new", "2026-12-05T08:00:00Z", prop.Currency, "Airbnb", "400.00", d1, d3, map[string]any{
		d1.String(): "200.00", d1.AddDays(1).String(): "200.00",
	})
	payload["payment_collect"] = "ota"
	webhookBody := map[string]any{"event": "booking", "property_id": *cp.ExternalPropertyID, "payload": payload}

	postSignedChannexWebhook(client, webhookBody, "wrong-secret", now).AssertStatus(401)
	postSignedChannexWebhook(client, webhookBody, "channex_whsec_test", now-600).AssertStatus(401)

	postSignedChannexWebhook(client, webhookBody, "channex_whsec_test", now).AssertOK()
	postSignedChannexWebhook(client, webhookBody, "channex_whsec_test", now).AssertOK()
	queued.AssertPushed(func(j queuetest.Job[jobs.ProcessChannexBookingRevision]) bool { return j.Job.RevisionRowID > 0 })

	rev, err := model.Query[models.ChannelBookingRevision]().WhereEq("revision_id", "rev-new-1").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := channels.ProcessChannexBookingRevision(ctx, rev.ID); err != nil {
		t.Fatal(err)
	}
	if err := channels.ProcessChannexBookingRevision(ctx, rev.ID); err != nil {
		t.Fatal(err)
	}

	if stayCount, _ := model.Query[models.Stay]().WhereEq("property_id", prop.ID).Count(ctx); stayCount != 1 {
		t.Fatalf("expected exactly 1 ingested stay, got %d", stayCount)
	}
	client.AssertDatabaseHas("payments", db.Values{"property_id": prop.ID, "method": "ota_collected", "amount": "400.00"})
	if updatedRev, _ := model.Find[models.ChannelBookingRevision](ctx, rev.ID); updatedRev.AcknowledgedAt == nil {
		t.Fatal("expected revision acknowledged after save")
	}
}

func TestChannexOverbookingCreatesUnassignedStayAndNotifiesStaff(t *testing.T) {
	client := tests.New(t, channexTestEnv())
	_ = queuetest.New(client)
	_ = notificationtest.New(client)
	httpclienttest.New(client).PreventStrayRequests().
		Respond("channex.fake.test/api/v1/booking_revisions/*/ack", httpclienttest.JSON(map[string]any{"meta": map[string]any{"message": "ok"}}))

	prop, owner, ut, unit, plan := seedChannelPropertyFixture(t, client)
	cp := setupSyncedChannelProperty(t, client, prop, ut, plan)
	ctx := client.Context()

	// Occupy the only unit for d1..d3 so the incoming OTA booking collides.
	d1 := prop.BusinessDate.AddDays(1)
	d3 := prop.BusinessDate.AddDays(3)
	if _, err := ledger.CreateStay(ctx, &prop, &owner, ledger.CreateStayInput{
		UnitTypeID: ut.ID, UnitID: new(unit.ID), RatePlanID: plan.ID,
		ArrivalDate: d1, DepartureDate: d3, Adults: 2, GuestName: "Direct Guest",
	}); err != nil {
		t.Fatal(err)
	}

	payload, _ := json.Marshal(map[string]any{
		"id": "rev-overbook-1", "booking_id": "chx-over-1", "unique_id": "BDC-999",
		"status": "new", "inserted_at": "2026-12-05T09:00:00Z", "currency": prop.Currency,
		"arrival_date": d1.String(), "departure_date": d3.String(), "ota_name": "Booking.com",
		"amount": "300.00", "customer": map[string]any{"name": "Overbooked Guest"},
		"rooms": []map[string]any{{"room_type_id": "chx-rt-ari", "rate_plan_id": "chx-rp-ari", "amount": "300.00", "occupancy": map[string]any{"adults": 2}}},
	})
	rev, _, err := channels.StoreChannelBookingRevision(ctx, prop.ID, cp.ID, payload)
	if err != nil {
		t.Fatal(err)
	}
	if err := channels.ProcessChannexBookingRevision(ctx, rev.ID); err != nil {
		t.Fatal(err)
	}

	updatedRev, _ := model.Find[models.ChannelBookingRevision](ctx, rev.ID)
	if updatedRev.StayID == nil {
		t.Fatal("expected overbooked stay created, not dropped")
	}
	stay, _ := model.Find[models.Stay](ctx, *updatedRev.StayID)
	if stay.UnitID != nil || !stay.Overbooked {
		t.Fatalf("expected unassigned overbooked stay, got unit_id=%v overbooked=%v", stay.UnitID, stay.Overbooked)
	}
	client.AssertDatabaseHas("channel_alerts", db.Values{"channel_property_id": cp.ID, "event": "overbooking"})
	client.AssertDatabaseHas("staff_notifications", db.Values{"property_id": prop.ID, "notification_type": "channel_overbooking"})
}

func ingestPayloadInTest(t *testing.T, client *laraveltest.Client, prop models.Property, cp models.ChannelProperty, payload map[string]any) models.ChannelBookingRevision {
	t.Helper()
	raw, _ := json.Marshal(payload)
	rev, _, err := channels.StoreChannelBookingRevision(client.Context(), prop.ID, cp.ID, raw)
	if err != nil {
		t.Fatal(err)
	}
	if err := channels.ProcessChannexBookingRevision(client.Context(), rev.ID); err != nil {
		t.Fatal(err)
	}
	updated, _ := model.Find[models.ChannelBookingRevision](client.Context(), rev.ID)
	return updated
}

func TestChannexModifyRepricesPostedNightViaReversalAndBlocksOutOfOrderRevision(t *testing.T) {
	client := tests.New(t, channexTestEnv())
	_ = queuetest.New(client)
	httpclienttest.New(client).PreventStrayRequests().
		Respond("channex.fake.test/api/v1/booking_revisions/*/ack", httpclienttest.JSON(map[string]any{"meta": map[string]any{"message": "ok"}}))

	prop, owner, ut, _, plan := seedChannelPropertyFixture(t, client)
	cp := setupSyncedChannelProperty(t, client, prop, ut, plan)
	ctx := client.Context()
	_, _ = db.Exec(ctx, "update taxes set enabled = false where property_id = ?", prop.ID)
	d0, d2 := prop.BusinessDate, prop.BusinessDate.AddDays(2)

	// 1. Ingest NEW booking at 200/night, check in, post night 1.
	rev1 := ingestPayloadInTest(t, client, prop, cp, makeChannexRevisionPayload(
		"rev-seq-1", "chx-mod-1", "new", "2026-12-05T08:00:00Z", prop.Currency, "Agoda", "400.00", d0, d2,
		map[string]any{d0.String(): "200.00", d0.AddDays(1).String(): "200.00"},
	))
	stayID := *rev1.StayID
	_, _ = ledger.TransitionStayStatus(ctx, &prop, &owner, stayID, models.StayCheckedIn)
	if _, err := ledger.PostNightCharge(ctx, &prop, &owner, stayID, &d0); err != nil {
		t.Fatal(err)
	}

	// 2. MODIFIED revision reprices night 1 from 200 -> 250 via immutable reversal + repost.
	ingestPayloadInTest(t, client, prop, cp, makeChannexRevisionPayload(
		"rev-seq-2", "chx-mod-1", "modified", "2026-12-05T09:00:00Z", prop.Currency, "Agoda", "450.00", d0, d2,
		map[string]any{d0.String(): "250.00", d0.AddDays(1).String(): "200.00"},
	))
	folio, _ := model.Query[models.Folio]().WhereEq("stay_id", stayID).First(ctx)
	if bal, _ := ledger.FolioBalance(ctx, folio.ID); !bal.Equal(numeric.MustParse("250.00")) {
		t.Fatalf("expected repriced folio balance 250.00, got %s", bal)
	}
	if lineCount, _ := model.Query[models.FolioLine]().WhereEq("folio_id", folio.ID).Count(ctx); lineCount != 3 {
		t.Fatalf("expected 3 immutable folio lines, got %d", lineCount)
	}

	// 3. Out-of-order older revision (08:30 < 09:00) must NOT undo the newer price.
	ingestPayloadInTest(t, client, prop, cp, makeChannexRevisionPayload(
		"rev-seq-stale", "chx-mod-1", "modified", "2026-12-05T08:30:00Z", prop.Currency, "Agoda", "360.00", d0, d2,
		map[string]any{d0.String(): "180.00", d0.AddDays(1).String(): "180.00"},
	))
	if bal, _ := ledger.FolioBalance(ctx, folio.ID); !bal.Equal(numeric.MustParse("250.00")) {
		t.Fatalf("out-of-order revision undid newer price: got %s", bal)
	}

	// 4. Cancellation marks stay cancelled without editing posted folio lines.
	ingestPayloadInTest(t, client, prop, cp, makeChannexRevisionPayload(
		"rev-seq-3", "chx-mod-1", "cancelled", "2026-12-05T10:00:00Z", prop.Currency, "Agoda", "0.00", d0, d2, nil,
	))
	if stayAfter, _ := model.Find[models.Stay](ctx, stayID); stayAfter.Status != models.StayCancelled {
		t.Fatalf("expected cancelled stay, got %s", stayAfter.Status)
	}
}
