package webhooks_test

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/feature"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/queuetest"

	"app/actions/channels"
	"app/actions/core"
	"app/actions/housekeeping"
	"app/actions/ledger"
	"app/database/factories"
	"app/events"
	"app/features"
	"app/jobs"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestGuestWebhookProducersOnlySendContactAndMergeOrAnonymizeIDs(t *testing.T) {
	client := tests.New(t)
	queuetest.New(client)
	ctx := client.Context()
	prop := client.Create(factories.Property)
	webhookEndpoint(t, client, prop.ID,
		models.WebhookGuestCreated, models.WebhookGuestUpdated, models.WebhookGuestMerged, models.WebhookGuestAnonymized)
	input := ledger.GuestInput{Name: "Aisyah Guest", Email: new("guest@example.com"), AddressLine1: new("Omit private address")}
	guest, err := ledger.CreateGuest(ctx, &prop, nil, input)
	if err != nil {
		t.Fatal(err)
	}
	payload := readWebhookData(t, client, prop.ID, models.WebhookGuestCreated)
	if !strings.Contains(payload, "guest@example.com") || strings.Contains(payload, "Omit private address") {
		t.Fatal(payload)
	}
	input.Phone = new("+60123456789")
	if _, err := ledger.UpdateGuest(ctx, &prop, nil, guest.ID, input); err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.SetGuestVIP(ctx, &prop, nil, guest.ID, true); err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.BlacklistGuest(ctx, &prop, nil, guest.ID, "Private reason"); err != nil {
		t.Fatal(err)
	}
	if got := readWebhookData(t, client, prop.ID, models.WebhookGuestUpdated); !strings.Contains(got, *input.Phone) || strings.Contains(got, "Private reason") {
		t.Fatal(got)
	}
	duplicate := client.Create(factories.Guest.For("property", prop))
	if err := ledger.MergeGuests(ctx, &prop, nil, guest.ID, duplicate.ID); err != nil {
		t.Fatal(err)
	}
	if got := readWebhookData(t, client, prop.ID, models.WebhookGuestMerged); !strings.Contains(got, fmt.Sprintf(`"removed_guest_id":%d`, duplicate.ID)) {
		t.Fatal(got)
	}
	if _, err := ledger.AnonymizeGuest(ctx, &prop, nil, guest.ID); err != nil {
		t.Fatal(err)
	}
	if got := readWebhookData(t, client, prop.ID, models.WebhookGuestAnonymized); got != fmt.Sprintf(`{"guest":{"id":%d}}`, guest.ID) {
		t.Fatal(got)
	}
	client.AssertDatabaseCount("webhook_deliveries", 4)
}

func TestBookingWebhookLifecycleAndWelcomeWithoutPIN(t *testing.T) {
	client := tests.New(t)
	queuetest.New(client)
	client.FreezeSecond()
	fixture := fixtures.CreateStayFixture(client)
	prop, owner := fixture.Prop, fixture.User
	webhookEndpoint(t, client, prop.ID, models.WebhookBookingCreated, models.WebhookBookingUpdated,
		models.WebhookStayCheckedIn, models.WebhookStayCheckedOut, models.WebhookStayWelcomeReady)
	ctx := client.Context()
	stay := fixtures.CreateBookedStay(t, fixture, prop.BusinessDate, prop.BusinessDate.AddDays(2), client)
	if got := readWebhookData(t, client, prop.ID, models.WebhookBookingCreated); !strings.Contains(got, stay.Reference) || !strings.Contains(got, "Aisyah Wong") || !strings.Contains(got, `"total":"600.00"`) {
		t.Fatal(got)
	}
	if _, err := ledger.AssignStayUnit(ctx, &prop, &owner, stay.ID, fixture.UnitB.ID, nil, "Unit move"); err != nil {
		t.Fatal(err)
	}
	if got := readWebhookData(t, client, prop.ID, models.WebhookBookingUpdated); !strings.Contains(got, fmt.Sprintf(`"unit_id":%d`, fixture.UnitB.ID)) {
		t.Fatal(got)
	}
	if _, err := ledger.TransitionStayStatus(ctx, &prop, &owner, stay.ID, models.StayCheckedIn); err != nil {
		t.Fatal(err)
	}
	readWebhookData(t, client, prop.ID, models.WebhookStayCheckedIn)
	welcome := jobs.SendStayWebhookWelcome{PropertyID: prop.ID, StayID: stay.ID}
	client.Attempt(welcome).AssertReleasedAfter(time.Minute)
	client.AssertDatabaseMissing("webhook_deliveries", db.Values{"property_id": prop.ID, "event": models.WebhookStayWelcomeReady})
	client.Travel(20 * time.Minute)
	client.Attempt(welcome).AssertSucceeded()
	client.Attempt(welcome).AssertSucceeded()
	if got := readWebhookData(t, client, prop.ID, models.WebhookStayWelcomeReady); !strings.Contains(got, `"pin":null`) || !strings.Contains(got, "signature=") {
		t.Fatal(got)
	}
	if _, err := ledger.TransitionStayStatus(ctx, &prop, &owner, stay.ID, models.StayCheckedOut); err != nil {
		t.Fatal(err)
	}
	readWebhookData(t, client, prop.ID, models.WebhookStayCheckedOut)
	client.AssertDatabaseCount("webhook_deliveries", 5)
}

func TestGroupCancellationCoalescesTheFinalBookingSnapshot(t *testing.T) {
	client := tests.New(t)
	queuetest.New(client)
	fixture := fixtures.CreateStayFixture(client)
	prop, owner := fixture.Prop, fixture.User
	webhookEndpoint(t, client, prop.ID, models.WebhookBookingCreated, models.WebhookBookingCancelled)
	booker := client.Create(factories.Guest.For("property", prop))
	first := ledger.CreateStayInput{UnitTypeID: fixture.UnitType.ID, RatePlanID: fixture.Plan.ID,
		UnitID: &fixture.UnitA.ID, Adults: 2, ArrivalDate: prop.BusinessDate, DepartureDate: prop.BusinessDate.AddDays(2)}
	second := first
	second.UnitID = &fixture.UnitB.ID
	ctx := client.Context()
	group, err := ledger.CreateStayGroup(ctx, &prop, &owner, ledger.CreateStayGroupInput{
		BookerID: booker.ID, BillingMode: models.BillingEachPays, Units: []ledger.CreateStayInput{first, second},
	})
	if err != nil {
		t.Fatal(err)
	}
	stays, err := model.Query[models.Stay]().WhereEq("property_id", prop.ID).WhereEq("stay_group_id", group.ID).OrderBy("id").Get(ctx)
	if err != nil || len(stays) != 2 {
		t.Fatalf("group stays: %v (%d)", err, len(stays))
	}
	if err := db.Transaction(ctx, func(ctx context.Context) error {
		for _, stay := range stays {
			if _, err := ledger.TransitionStayStatus(ctx, &prop, &owner, stay.ID, models.StayCancelled); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if got := readWebhookData(t, client, prop.ID, models.WebhookBookingCancelled); strings.Count(got, `"status":"cancelled"`) != 3 {
		t.Fatal(got)
	}
	client.AssertDatabaseCount("webhook_deliveries", 2)
}

func TestPaymentRefundAndFolioWebhooksSkipReplaysAndVoids(t *testing.T) {
	client := tests.New(t)
	queuetest.New(client)
	fixture := fixtures.CreateStayFixture(client)
	prop, owner := fixture.Prop, fixture.User
	webhookEndpoint(t, client, prop.ID, models.WebhookPaymentReceived, models.WebhookPaymentRefunded, models.WebhookFolioClosed)
	stay := fixtures.CreateBookedStay(t, fixture, prop.BusinessDate, prop.BusinessDate.AddDays(1), client)
	ctx := client.Context()
	input := ledger.RecordPaymentInput{Amount: numeric.MustParse("50"), Purpose: models.PurposeAdvance, IdempotencyKey: "receipt-one"}
	res, err := ledger.RecordCashPayment(ctx, &prop, &owner, stay.ID, input)
	if err != nil {
		t.Fatal(err)
	}
	if replay, err := ledger.RecordCashPayment(ctx, &prop, &owner, stay.ID, input); err != nil || !replay.Replayed {
		t.Fatalf("expected payment replay: %v", err)
	}
	if _, err := ledger.RefundPayment(ctx, &prop, &owner, stay.ID, res.Payment.ID, ledger.RefundPaymentInput{
		Amount: input.Amount, IdempotencyKey: "refund-one",
	}); err != nil {
		t.Fatal(err)
	}
	input.IdempotencyKey = "receipt-two"
	res, err = ledger.RecordCashPayment(ctx, &prop, &owner, stay.ID, input)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.VoidPayment(ctx, &prop, &owner, stay.ID, res.Payment.ID, "void-two", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.CloseFolio(ctx, &prop, &owner, stay.ID); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("webhook_deliveries", 4)
	readWebhookData(t, client, prop.ID, models.WebhookPaymentRefunded)
	readWebhookData(t, client, prop.ID, models.WebhookFolioClosed)
}

func TestOperationsWebhookProducersUseCuratedPayloads(t *testing.T) {
	client := tests.New(t)
	queuetest.New(client)
	fixture := fixtures.CreateStayFixture(client)
	prop, owner := fixture.Prop, fixture.User
	webhookEndpoint(t, client, prop.ID, models.WebhookRoomCleaned, models.WebhookRoomMaintenanceFlagged,
		models.WebhookNightAuditCompleted, models.WebhookChannelAlert, models.WebhookAIEscalated)
	ctx := client.Context()
	task, err := housekeeping.CreateManualCleaningTask(ctx, &prop, &owner, housekeeping.ManualCleaningTaskInput{UnitID: fixture.UnitA.ID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := housekeeping.UpdateCleaningTaskStatus(ctx, &prop, &owner, task.ID, models.CleaningClean, true); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if _, err := housekeeping.UpdateCleaningTaskNotes(ctx, &prop, &owner, task.ID, new("Tap needs repair"), true); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := ledger.RunNightAudit(ctx, &prop, &owner, models.AuditTriggerManual, false, ""); err != nil {
		t.Fatal(err)
	}
	channel := models.ChannelProperty{PropertyID: prop.ID, Status: models.ChannelPropertySynced}
	if err := model.Create(ctx, &channel); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := channels.RecordChannelAlert(ctx, prop.ID, channel.ID, models.AlertBookingUnmappedRoom, new("external"), new("revision"), `{"private":"never sent"}`); err != nil {
			t.Fatal(err)
		}
	}
	if got := readWebhookData(t, client, prop.ID, models.WebhookChannelAlert); strings.Contains(got, "never sent") {
		t.Fatal(got)
	}
	if err := event.Dispatch(ctx, events.AIEscalated{
		PropertyID: prop.ID, ThreadID: "0193b6f2-5c1e-7d3a-9a1f-4c2b8e7d6a10",
		Place: "lobby", EscalatedAt: date.Now(ctx), Summary: "Guest asked about a late arrival.",
	}); err != nil {
		t.Fatal(err)
	}
	readWebhookData(t, client, prop.ID, models.WebhookAIEscalated)
	readWebhookData(t, client, prop.ID, models.WebhookNightAuditCompleted)
	readWebhookData(t, client, prop.ID, models.WebhookRoomCleaned)
	client.AssertDatabaseCount("webhook_deliveries", 5)
}

func TestNoShowSendsBookingHookAndUndoCheckInSendsNoCheckout(t *testing.T) {
	client := tests.New(t)
	queuetest.New(client)
	fixture := fixtures.CreateStayFixture(client)
	prop, owner := fixture.Prop, fixture.User
	webhookEndpoint(t, client, prop.ID, models.WebhookBookingNoShow, models.WebhookStayCheckedOut)
	ctx := client.Context()
	stay := fixtures.CreateBookedStay(t, fixture, prop.BusinessDate, prop.BusinessDate.AddDays(1), client)
	if _, err := ledger.TransitionStayStatus(ctx, &prop, &owner, stay.ID, models.StayCheckedIn); err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.UndoCheckIn(ctx, &prop, &owner, stay.ID, "Check-in was accidental"); err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.MarkStayNoShow(ctx, &prop, &owner, stay.ID, ledger.StaffNoShowInput{DoNotCharge: true, Reason: "Guest did not arrive"}); err != nil {
		t.Fatal(err)
	}
	readWebhookData(t, client, prop.ID, models.WebhookBookingNoShow)
	client.AssertDatabaseCount("webhook_deliveries", 1)
}

func TestWelcomeWebhookIncludesReadyDoorPIN(t *testing.T) {
	client := tests.New(t)
	queuetest.New(client)
	fixture := fixtures.CreateStayFixture(client)
	prop, owner := fixture.Prop, fixture.User
	webhookEndpoint(t, client, prop.ID, models.WebhookStayWelcomeReady)
	ctx := client.Context()
	if err := feature.For(&prop).Activate(ctx, features.DoorLocks); err != nil {
		t.Fatal(err)
	}
	stay := fixtures.CreateBookedStay(t, fixture, prop.BusinessDate, prop.BusinessDate.AddDays(2), client)
	if _, err := ledger.TransitionStayStatus(ctx, &prop, &owner, stay.ID, models.StayCheckedIn); err != nil {
		t.Fatal(err)
	}
	lock := models.DoorLock{PropertyID: prop.ID, UnitID: stay.UnitID, Provider: models.LockProviderTTLock, TTLockLockID: new(int64(101)), Name: "Unit lock"}
	if err := model.Create(ctx, &lock); err != nil {
		t.Fatal(err)
	}
	encrypter, err := crypt.From(ctx)
	if err != nil {
		t.Fatal(err)
	}
	now := date.Now(ctx)
	pin := models.DoorPasscode{
		PropertyID: prop.ID, DoorLockID: lock.ID, StayID: &stay.ID, Kind: models.PasscodeKindGenerated,
		Status: models.PasscodeActive, CodeEncrypted: new(encrypter.EncryptString("839231")), Label: "Guest PIN",
		StartsAt: now, EndsAt: now.Add(time.Hour), IdempotencyKey: "ready-pin",
	}
	if err := model.Create(ctx, &pin); err != nil {
		t.Fatal(err)
	}
	client.Attempt(jobs.SendStayWebhookWelcome{PropertyID: prop.ID, StayID: stay.ID}).AssertSucceeded()
	if got := readWebhookData(t, client, prop.ID, models.WebhookStayWelcomeReady); !strings.Contains(got, `"pin":"839231"`) {
		t.Fatal(got)
	}
}

func readWebhookData(t *testing.T, client *laraveltest.Client, propertyID int64, kind models.WebhookEvent) string {
	t.Helper()
	delivery, err := core.WebhookDeliveryQuery(propertyID).WhereEq("event", kind).OrderByDesc("id").First(client.Context())
	if err != nil {
		t.Fatalf("%s: %v", kind, err)
	}
	var payload struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal([]byte(delivery.Body.Value), &payload); err != nil {
		t.Fatal(err)
	}
	return string(payload.Data)
}
