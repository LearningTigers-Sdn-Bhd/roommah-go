package settings_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/ledger"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestPrintingAppliesLetterheadAndPreservesIssuedNumbers(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	fx := fixtures.CreateStayFixture(client)
	fx.Prop.AddressLine1 = new("21 Quay Road")
	fx.Prop.ContactEmail = new("host@example.test")
	if err := model.Save(ctx, &fx.Prop); err != nil {
		t.Fatal(err)
	}
	stay := fixtures.CreateBookedStay(t, fx, fx.Prop.BusinessDate, fx.Prop.BusinessDate.AddDays(1), client)
	original, err := ledger.RecordCashPayment(ctx, &fx.Prop, &fx.User, stay.ID, ledger.RecordPaymentInput{
		Amount: numeric.MustParse("80.00"), Purpose: models.PurposeAdvance, IdempotencyKey: "print-original",
	})
	if err != nil {
		t.Fatal(err)
	}
	path := "/p/" + fx.Prop.Code + "/settings/printing"
	client.ActingAs(&fx.User).Put(path, url.Values{
		"show_address": {"true"}, "show_contact": {"false"}, "show_registration_number": {"true"}, "show_tin": {"false"},
		"invoice_prefix": {"bill"}, "receipt_prefix": {"pay"}, "refund_prefix": {"back"}, "footer": {"Thank you for staying with us."},
	}).AssertRedirect(path)
	second, err := ledger.RecordCashPayment(ctx, &fx.Prop, &fx.User, stay.ID, ledger.RecordPaymentInput{
		Amount: numeric.MustParse("20.00"), Purpose: models.PurposeAdvance, IdempotencyKey: "print-second",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(original.Payment.DocumentNumber(), "RCP-") || second.Payment.DocumentNumber() != "PAY-"+fx.Prop.Code+"-00002" {
		t.Fatal("receipt prefix must apply on future documents and continue the sequence")
	}
	for _, paid := range []ledger.PaymentResult{original, second} {
		refund, err := ledger.RefundPayment(ctx, &fx.Prop, &fx.User, stay.ID, paid.Payment.ID, ledger.RefundPaymentInput{
			Amount: paid.Payment.Amount, IdempotencyKey: "print-" + paid.Payment.DocumentNumber(),
		})
		if err != nil || !strings.HasPrefix(refund.Payment.DocumentNumber(), "BACK-") {
			t.Fatalf("custom refund prefix failed: %v", err)
		}
	}
	folio, err := ledger.CloseFolio(ctx, &fx.Prop, &fx.User, stay.ID)
	if err != nil || folio.InvoiceNumber == nil || *folio.InvoiceNumber != "BILL-"+fx.Prop.Code+"-00001" {
		t.Fatalf("custom invoice prefix failed: %v", err)
	}
	invoice, err := ledger.BuildFolioInvoice(ctx, &fx.Prop, stay.ID)
	if err != nil {
		t.Fatal(err)
	}
	header := strings.Join(invoice.Letterhead.Lines, " ")
	if !strings.Contains(header, "21 Quay Road") || strings.Contains(header, "host@example.test") || invoice.Letterhead.Footer == nil {
		t.Fatal("letterhead did not honor saved printing settings")
	}
}
