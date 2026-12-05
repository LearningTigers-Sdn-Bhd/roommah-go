package ledger_test

import (
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/numeric"

	"app/actions/access"
	"app/actions/ledger"
	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestFolioPageSendsServerDecidedPermissionFlagsAndOnlineState(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"CURLEC_TEST_KEY_ID":         "",
		"CURLEC_TEST_KEY_SECRET":     "",
		"CURLEC_TEST_WEBHOOK_SECRET": "",
	}))
	ctx := client.Context()
	prop, owner, stay := seedStayForFolioTests(t, client)

	if _, err := ledger.RecordCashPayment(ctx, &prop, &owner, stay.ID, ledger.RecordPaymentInput{
		Purpose: models.PurposeAdvance, Amount: numeric.MustParse("50.00"), IdempotencyKey: "folio-perm-pay-1",
	}); err != nil {
		t.Fatal(err)
	}

	folioURL := "/p/" + prop.Code + "/stays/" + fixtures.Itoa(stay.ID) + "/folio"

	// Owner receives all can* flags = true, payment row refund/void actions, and onlinePaymentsEnabled = false.
	client.ActingAs(&owner).Get(folioURL).AssertOK().
		AssertInertia("Stays/Folio").
		AssertProp("can.postCharge", true).
		AssertProp("can.recordPayment", true).
		AssertProp("can.refund", true).
		AssertProp("can.refundOtherMethod", true).
		AssertProp("can.voidFolio", true).
		AssertProp("can.printInvoice", true).
		AssertProp("onlinePaymentsEnabled", false).
		AssertSee(`"canRefund":true`).
		AssertSee(`"canVoidPayment":true`)

	// View-only custom role receives every mutating can* flag = false and zero row actions.
	viewerRole, err := access.CreateCustomRole(ctx, &prop, &owner, true, "Stay Viewer", []models.Permission{models.PermReservationsView})
	if err != nil {
		t.Fatal(err)
	}
	viewer := client.Create(factories.User)
	tests.TrustBrowser(t, client, viewer)
	fixtures.AttachMembership(t, client, prop, viewer, viewerRole)

	client.ActingAs(&viewer).Get(folioURL).AssertOK().
		AssertInertia("Stays/Folio").
		AssertProp("can.postCharge", false).
		AssertProp("can.recordPayment", false).
		AssertProp("can.refund", false).
		AssertProp("can.refundOtherMethod", false).
		AssertProp("can.voidFolio", false).
		AssertProp("can.printInvoice", false).
		AssertSee(`"canRefund":false`).
		AssertSee(`"canVoidPayment":false`)
}
