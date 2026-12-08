package cityledger_test

import (
	"fmt"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/actions/ledger"
	"app/database/factories"
	"app/models"
)

func TestArPaymentReferenceWarning(t *testing.T) {
	f := setupAr(t, "")
	method := f.paymentMethod(t, models.MethodBankTransfer, true, true)
	url := f.paymentsURL(f.company.ID) + "/reference-check"
	client := f.client.ActingAs(&f.actor)
	check := func(input string, want any) {
		t.Helper()
		client.PostJSON(url, map[string]string{"reference": input}).AssertOK().AssertJSONPath("warning", want)
	}

	ar := f.client.Create(factories.ArPayment, func(p *models.ArPayment) {
		p.PropertyID, p.CompanyID, p.PaymentMethodID, p.ReceivedBy = f.prop.ID, f.company.ID, method.ID, f.actor.ID
		p.Reference, p.ReceiptNumber = new("MBB-88231"), new("RC-0045")
		p.ReceivedOn = date.Date{Year: 2026, Month: 10, Day: 8}
	})
	check("MBB-88231", "Reference MBB-88231 was already recorded as AR payment RC-0045 on 08 Oct. Check it is not the same money before you record it.")
	ctx := client.Context()
	if err := ledger.VoidArPayment(ctx, &f.actor, f.prop.ID, f.company.ID, ar.ID); err != nil {
		t.Fatal(err)
	}
	check("MBB-88231", nil)

	folio := f.folio
	folio.Number = "F-0031"
	f.exec(t, "update folios set number = ? where id = ?", folio.Number, folio.ID)
	paid := f.folioReferencePayment(t, folio, " MBB-88231 ", "R-1002", 7, nil)
	check("  mbb-88231 ", "Reference mbb-88231 was already recorded on folio F-0031 (receipt R-1002) on 07 Oct. Check it is not the same money before you record it.")
	check("MBB-8823", nil)
	check("   ", nil)
	f.folioReferencePayment(t, folio, "MBB-88231", "RF-1", 6, &paid.ID)
	f.folioReferencePayment(t, folio, "REFUND-ONLY", "RF-2", 6, &paid.ID)
	check("REFUND-ONLY", nil)

	stay := f.stay(t, models.StayCheckedIn)
	guestFolio := models.Folio{PropertyID: f.prop.ID, StayID: &stay.ID, Number: "F-0032", Status: models.FolioOpen}
	mustArCreate(t, f.client, &guestFolio)
	f.folioReferencePayment(t, guestFolio, "MBB-88231", "R-1003", 8, nil)
	f.folioReferencePayment(t, guestFolio, "STAY-GROUP", "R-1004", 8, nil)
	check("STAY-GROUP", "Reference STAY-GROUP was already recorded on folio F-0032 (receipt R-1004) on 08 Oct. Check it is not the same money before you record it.")

	before := f.recordAr(t, ledger.ArPaymentInput{
		Amount: "200.00", PaymentMethodID: method.ID, IdempotencyKey: "same-reference",
		Reference: "MBB-88231", ReceivedOn: date.Date{Year: 2026, Month: 10, Day: 9},
	}).Payment
	check("MBB-88231", "Reference MBB-88231 was already recorded on folio F-0031 (receipt R-1002) on 07 Oct, and 2 more. Check it is not the same money before you record it.")
	other := f.client.Create(factories.Company.For("property", f.prop))
	client.PostJSON(f.paymentsURL(other.ID)+"/reference-check", map[string]string{"reference": "MBB-88231"}).
		AssertOK().AssertJSONPath("warning", nil)
	f.client.AssertDatabaseCount("ar_payments", 2)
	f.assertArPaymentEvents(t, "ar_payment.recorded", 1)
	assertUnallocated(t, ctx, before, "200.00")
}

func (f arFixture) folioReferencePayment(t *testing.T, folio models.Folio, reference, number string, day int, refundOf *int64) models.Payment {
	t.Helper()
	on := date.Date{Year: 2026, Month: 10, Day: day}
	line := f.line(t, folio, "-100.00", func(l *models.FolioLine) {
		l.PostingDate, l.ServiceDate, l.Kind = on, on, models.TransactionPayment
		if refundOf != nil {
			l.Kind, l.Amount, l.UnitAmount = models.TransactionRefund, numeric.MustParse("100.00"), numeric.MustParse("100.00")
		}
	})
	payment := models.Payment{
		PropertyID: f.prop.ID, FolioID: folio.ID, FolioLineID: line.ID, Method: models.PaymentBankTransfer,
		Purpose: models.PurposeAdvance, Amount: numeric.MustParse("100.00"), Reference: &reference,
		ReceivedOn: on, ReceivedAt: date.Now(f.client.Context()), ReceiptNumber: &number, RefundOfID: refundOf,
	}
	if refundOf != nil {
		payment.ReceiptNumber, payment.RefundNumber, payment.RefundReason = nil, &number, new(fmt.Sprintf("Refund %s", number))
	}
	mustArCreate(t, f.client, &payment)
	return payment
}
