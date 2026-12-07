package ledger_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/ledger"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestFolioCreditRefundTakesNewestPaymentsFirstAndDepositsLast(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop, owner, stay := seedStayForFolioTests(t, client)
	card, _ := model.Query[models.PaymentMethodConfig]().WhereEq("property_id", prop.ID).WhereEq("type", models.MethodCard).First(ctx)
	bank, _ := model.Query[models.PaymentMethodConfig]().WhereEq("property_id", prop.ID).WhereEq("type", models.MethodBankTransfer).First(ctx)
	pay := func(method models.PaymentMethodConfig, purpose models.PaymentPurpose, amount, key string) models.Payment {
		t.Helper()
		ref := key
		res, err := ledger.RecordPayment(ctx, &prop, &owner, stay.ID, ledger.RecordPaymentInput{PaymentMethodID: new(method.ID), Purpose: purpose,
			Amount: numeric.MustParse(amount), Reference: &ref, IdempotencyKey: key})
		if err != nil {
			t.Fatalf("record %s: %v", key, err)
		}
		return res.Payment
	}
	deposit := pay(card, models.PurposeSecurityDeposit, "100.00", "dep")
	advance := pay(card, models.PurposeAdvance, "50.00", "adv")
	transfer := pay(bank, models.PurposeAdvance, "80.00", "bank")

	folioURL := "/p/" + prop.Code + "/stays/" + fixtures.Itoa(stay.ID) + "/folio"
	refunds := "/p/" + prop.Code + "/stays/" + fixtures.Itoa(stay.ID) + "/credit-refunds"
	client = client.ActingAs(&owner)
	client.PostJSON(refunds, map[string]any{"amount": "100.00", "idempotency_key": "cr-1"}).AssertRedirect(folioURL)
	client.PostJSON(refunds, map[string]any{"amount": "100.00", "idempotency_key": "cr-1"}).AssertRedirect(folioURL)
	client.AssertDatabaseHas("payments", db.Values{"refund_of_id": transfer.ID, "amount": "80.00"})
	client.AssertDatabaseHas("payments", db.Values{"refund_of_id": advance.ID, "amount": "20.00"})
	client.AssertDatabaseMissing("payments", db.Values{"refund_of_id": deposit.ID})

	client.PostJSON(refunds, map[string]any{"amount": "130.01", "idempotency_key": "cr-2"}).AssertInvalid("amount")
	client.PostJSON(refunds, map[string]any{"amount": "130.00", "idempotency_key": "cr-3"}).AssertRedirect(folioURL)
	client.AssertDatabaseHas("payments", db.Values{"refund_of_id": advance.ID, "amount": "30.00"})
	client.AssertDatabaseHas("payments", db.Values{"refund_of_id": deposit.ID, "amount": "100.00"})
	client.PostJSON(refunds, map[string]any{"amount": "1.00", "idempotency_key": "cr-4"}).AssertInvalid("amount")
}
