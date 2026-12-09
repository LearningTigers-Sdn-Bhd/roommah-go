package guestapp_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"

	"app/actions/guestapp"
	"app/actions/kiosk"
	"app/mails"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestConciergeWalkInRM100CaptureKeepsHoldAndAnnouncesOnce(t *testing.T) {
	const webhook = "walk-in-webhook"
	client := tests.New(t, laraveltest.Env(map[string]string{
		"CURLEC_BASE_URL": "https://curlec.fake.test", "CURLEC_TEST_KEY_ID": "test-key",
		"CURLEC_TEST_KEY_SECRET": "walk-in-key", "CURLEC_TEST_WEBHOOK_SECRET": webhook,
	}))
	emails := mailtest.New(client)
	httpclienttest.New(client).PreventStrayRequests().
		Respond("curlec.fake.test/v1/orders", httpclienttest.JSON(map[string]any{"id": "order_walk_in", "amount": 10000, "currency": "MYR"}))
	fx := walkInFixture(t, client, "100.00")
	if _, err := guestapp.SaveConciergeSettings(client.Context(), &fx.Prop, &fx.User, guestapp.ConciergeSettingsInput{
		TestPaymentsEnabled: new(true),
	}); err != nil {
		t.Fatal(err)
	}
	path := "/stay/" + fx.Prop.Code + "/walk-in"
	details := fmt.Sprintf("%s/details?unit_type_id=%d", path, fx.UnitType.ID)
	form := walkInDetails(t, client, details, "100.00")
	res := client.WithoutRedirects().PostJSON(path, form).AssertStatus(302)
	link := res.Header.Get("Location")
	checkout := client.Get(link).AssertInertia("Guest/Concierge").Prop[string]("actions.paymentUrl")
	client.PostJSON(checkout, nil).AssertCreated().AssertJSONPath("amount_sen", 10000)
	emails.AssertQueuedTimes[mails.BookingConfirmation](0)

	paid := `{"event":"order.paid","payload":{"order":{"entity":{"id":"order_walk_in"}},"payment":{"entity":{"id":"pay_walk_in","order_id":"order_walk_in","amount":10000,"currency":"MYR"}}}}`
	fixtures.PostSignedCurlec(client, webhook, "walkin_paid", paid).AssertOK()
	fixtures.PostSignedCurlec(client, webhook, "walkin_replay", paid).AssertOK()
	client.Travel(11 * time.Minute)
	if err := kiosk.ReleaseExpiredWalkInHolds(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("stays", db.Values{"property_id": fx.Prop.ID, "status": models.StayConfirmed, "kiosk_walk_in_expires_at": nil})
	client.AssertDatabaseHas("payments", db.Values{"property_id": fx.Prop.ID, "purpose": models.PurposeAdvance, "amount": "100.00"})
	client.AssertDatabaseCount("payments", 1)
	emails.AssertQueuedTimes[mails.BookingConfirmation](1)
}
