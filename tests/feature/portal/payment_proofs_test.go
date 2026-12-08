package portal_test

import (
	"errors"
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions/ledger"
	"app/actions/portal"
	"app/actions/reports"
	"app/database/factories"
	"app/models"
)

var slipFile = webtest.File{Field: "file", Name: "transfer.pdf", Content: []byte("%PDF-1.4\ntransfer")}

func (f portalFixture) bankMethod(t *testing.T) int64 {
	t.Helper()
	method, err := db.SelectOne[int64](f.client.Context(), "select id from payment_methods where property_id = ? and type = 'bank_transfer' and active order by id limit 1", f.prop.ID)
	if err != nil {
		t.Fatal(err)
	}
	return method
}

func (f portalFixture) openBusinessDate(t *testing.T) {
	t.Helper()
	f.exec(t, `insert into business_dates (property_id, date, status, opened_at) values (?, ?, 'open', now())
		on conflict (property_id, date) do nothing`, f.prop.ID, f.prop.BusinessDate)
}

func TestBookingProofsPostAdvanceOnceAndRemainOutsideAr(t *testing.T) {
	f := newPortalFixture(t)
	f.ready(t)
	f.openBusinessDate(t)
	method := f.bankMethod(t)
	f.exec(t, "update companies set direct_bill_enabled = false where id = ?", f.company.ID)

	for _, tc := range []struct{ amount, left string }{{"200.00", "0.00"}, {"80.00", "120.00"}} {
		assertBookingProofPostsAdvance(t, f, method, tc.amount, tc.left)
	}
	f.client.AssertDatabaseCount("payments", 2)
	f.client.AssertDatabaseEmpty("ar_payments")
}

func assertBookingProofPostsAdvance(t *testing.T, f portalFixture, method int64, amount, left string) {
	t.Helper()
	ctx := f.client.Context()
	group, _ := f.group(t, f.company.ID, "200.00")
	f.client.Create(factories.Stay.For("property", f.prop), func(stay *models.Stay) {
		stay.StayGroupID, stay.GuestID = &group.ID, group.BookerID
		stay.Status = models.StayCheckedOut
	})
	group.DepositDueAt = new(date.Now(ctx).AddDate(0, 0, 2))
	group.DepositPercent = new(100)
	if err := model.Save(ctx, &group); err != nil {
		t.Fatal(err)
	}
	path := f.bookingURL(group)
	f.client.ActingAs(&f.user).From(path+"/payments").Upload(path+"/payment-proofs", url.Values{
		"amount": {amount}, "reference": {"MBB-778812"},
	}, slipFile).AssertRedirect(path + "/payments")

	scope := ledger.PaymentProofScope{PropertyID: f.prop.ID, GroupID: group.ID}
	proofs, err := ledger.PaymentProofs(ctx, scope)
	if err != nil || len(proofs) != 1 || proofs[0].Status != models.PaymentProofSubmitted {
		t.Fatalf("upload did not create one pending proof: %+v, %v", proofs, err)
	}
	view, err := ledger.ViewReservationPaymentSchedule(ctx, &f.prop, group)
	if err != nil || len(view.Stages) != 1 || view.Stages[0].Status != models.PaymentStageProof {
		t.Fatalf("schedule did not show proof received: %+v, %v", view, err)
	}
	id := proofs[0].ID
	file := fmt.Sprintf("%s/payment-proofs/%d/file", path, id)
	f.client.ActingAs(&f.user).Get(file).AssertOK().AssertHeader("Cache-Control", "private, no-store")
	staffPath := fmt.Sprintf("/p/%s/stay-groups/%d/payment-proofs/%d/accept", f.prop.Code, group.ID, id)
	f.client.ActingAs(&f.user).PostJSON(staffPath, map[string]int64{"payment_method_id": method}).AssertNotFound()
	f.client.ActingAs(&f.staff).From(fmt.Sprintf("/p/%s/stay-groups/%d/folios", f.prop.Code, group.ID)).WithoutRedirects().
		PostJSON(staffPath, map[string]int64{"payment_method_id": method}).AssertStatus(302)
	if err := ledger.AcceptPaymentProof(ctx, &f.prop, &f.staff, scope, id, method); !errors.Is(err, ledger.ErrProofReviewed) {
		t.Fatalf("second acceptance returned %v", err)
	}
	proof, err := ledger.FindPaymentProof(ctx, scope, id)
	if err != nil || proof.PaymentID == nil {
		t.Fatalf("proof has no recorded payment: %+v, %v", proof, err)
	}
	payment, err := model.Find[models.Payment](ctx, *proof.PaymentID)
	if err != nil || payment.Purpose != models.PurposeAdvance || payment.Amount.String() != amount ||
		payment.Reference == nil || *payment.Reference != "MBB-778812" {
		t.Fatalf("incorrect advance payment: %+v, %v", payment, err)
	}
	view, err = ledger.ViewReservationPaymentSchedule(ctx, &f.prop, group)
	if err != nil || view.Paid.String() != amount || view.LeftToPay.String() != left {
		t.Fatalf("incorrect schedule after acceptance: %+v, %v", view, err)
	}
	statement, err := reports.BuildCompanyStatement(ctx, &f.prop, f.company, f.prop.BusinessDate, f.prop.BusinessDate)
	if err != nil || statement.ClosingBalance.Sign() != 0 || len(statement.Sections[1].Rows) == 0 {
		t.Fatalf("booking payment did not stay outside AR: %+v, %v", statement, err)
	}
}

func TestInvoicedBookingSlipAllocatesToBookingFirst(t *testing.T) {
	f := newPortalFixture(t)
	f.ready(t)
	f.openBusinessDate(t)
	ctx := f.client.Context()
	group, folio := f.group(t, f.company.ID, "200.00")
	f.exec(t, "update folios set status = 'closed' where id = ?", folio.ID)
	older := f.invoice(t, f.company.ID, "300.00", "2026-09-30", nil)
	target := f.invoice(t, f.company.ID, "200.00", "2026-11-13", &folio.ID)

	path := f.bookingURL(group)
	f.client.ActingAs(&f.user).From(path+"/payments").Upload(path+"/payment-proofs", url.Values{"amount": {"250.00"}}, slipFile).
		AssertRedirect(path + "/payments")
	scope := ledger.PaymentProofScope{PropertyID: f.prop.ID, CompanyID: f.company.ID}
	slips, err := ledger.PaymentProofs(ctx, scope)
	if err != nil || len(slips) != 1 || slips[0].ArInvoiceID == nil || *slips[0].ArInvoiceID != target.ID {
		t.Fatalf("expected slip for booking invoice: %+v, %v", slips, err)
	}
	id := slips[0].ID
	staffPath := fmt.Sprintf("%s/payment-slips/%d/accept", f.companyURL(), id)
	f.client.ActingAs(&f.staff).From(f.companyURL()+"/payments").WithoutRedirects().PostJSON(staffPath, map[string]int64{"payment_method_id": f.bankMethod(t)}).AssertStatus(302)
	open, err := ledger.OpenArInvoices(ctx, f.prop.ID, f.company.ID)
	if err != nil || len(open) != 1 || open[0].ID != older.ID || open[0].Balance.String() != "250.00" {
		t.Fatalf("target invoice should receive 200.00 and older invoice 50.00: %+v, %v", open, err)
	}
	settled, err := model.Find[models.ArInvoice](ctx, target.ID)
	if err != nil || settled.Status != models.ArInvoiceSettled {
		t.Fatalf("target invoice was not settled: %+v, %v", settled, err)
	}
	f.client.AssertDatabaseCount("ar_payments", 1)
}

func TestAccountSlipBalancesAndBankAccounts(t *testing.T) {
	for _, tc := range []struct{ paid, balance, overdue, credit string }{
		{"200.00", "300.00", "300.00", "0.00"},
		{"700.00", "-200.00", "0.00", "200.00"},
	} {
		t.Run(tc.paid, func(t *testing.T) {
			f := newPortalFixture(t)
			f.ready(t)
			f.openBusinessDate(t)
			ctx := f.client.Context()
			invoice := f.invoice(t, f.company.ID, "500.00", "2026-09-30", nil)
			assertSummary(t, f, "500.00", "500.00", "0.00")
			path := f.base() + "/statements/payment-slips"
			scope := ledger.PaymentProofScope{PropertyID: f.prop.ID, CompanyID: f.company.ID}

			values := url.Values{"amount": {tc.paid}}
			bank := models.PropertyBankAccount{PropertyID: f.prop.ID, BankName: "Bank A", AccountName: "Property", AccountNumber: "123",
				Position: 1, Active: true}
			if tc.paid == "700.00" {
				mustCreate(t, f.client, &bank)
			}
			f.client.ActingAs(&f.user).From(f.base()+"/statements/slips").WithoutRedirects().Upload(path, values, slipFile).AssertStatus(302)
			slips, err := ledger.PaymentProofs(ctx, scope)
			if err != nil || len(slips) != 1 {
				t.Fatalf("account slip not saved: %+v %v", slips, err)
			}
			slip := slips[0]
			if (bank.ID == 0 && slip.BankAccountID != nil) || (bank.ID != 0 && (slip.BankAccountID == nil || *slip.BankAccountID != bank.ID)) {
				t.Fatalf("incorrect bank account: %v", slip.BankAccountID)
			}
			if err := ledger.AcceptPaymentProof(ctx, &f.prop, &f.staff, scope, slip.ID, f.bankMethod(t)); err != nil {
				t.Fatal(err)
			}
			assertSummary(t, f, tc.balance, tc.overdue, tc.credit)
			f.client.ActingAs(&f.user).Get(fmt.Sprintf("%s/statements/invoices/%d/pdf", f.base(), invoice.ID)).AssertOK()
		})
	}
}

func assertSummary(t *testing.T, f portalFixture, balance, overdue, credit string) {
	t.Helper()
	summary, err := portal.StatementSummary(f.client.Context(), f.prop, f.company.ID)
	if err != nil || summary.Balance.Round(2).String() != balance || summary.Overdue.Round(2).String() != overdue ||
		summary.Credit.Round(2).String() != credit {
		t.Fatalf("statement summary %+v, %v, want %s/%s/%s", summary, err, balance, overdue, credit)
	}
}

func TestProofUploadRejectAndFileIsolation(t *testing.T) {
	f := newPortalFixture(t)
	f.ready(t)
	other := f.client.Create(factories.Company.For("property", f.prop))
	ctx := f.client.Context()
	group, _ := f.group(t, f.company.ID, "200.00")
	otherGroup, _ := f.group(t, other.ID, "200.00")
	path := f.bookingURL(group) + "/payment-proofs"
	for index, name := range []string{"First", "Second"} {
		mustCreate(t, f.client, &models.PropertyBankAccount{PropertyID: f.prop.ID, BankName: name,
			AccountName: name, AccountNumber: name, Position: index + 1, Active: true})
	}
	values := url.Values{"amount": {"200.00"}}
	f.client.ActingAs(&f.user).Upload(f.bookingURL(otherGroup)+"/payment-proofs", values, slipFile).AssertNotFound()
	f.client.ActingAs(&f.user).From(f.bookingURL(group)+"/payments").Upload(path, values, slipFile).AssertInvalid("bank_account_id")
	values.Set("bank_account_id", "999999999")
	f.client.ActingAs(&f.user).Upload(path, values, slipFile).AssertInvalid("bank_account_id")
	bank, err := db.SelectOne[int64](ctx, "select id from property_bank_accounts where property_id = ? order by id limit 1", f.prop.ID)
	if err != nil {
		t.Fatal(err)
	}
	values.Set("bank_account_id", fmt.Sprint(bank))
	f.client.ActingAs(&f.user).Upload(path, values, webtest.File{Field: "file", Name: "fake.pdf", Content: []byte("plain text")}).AssertInvalid("file")
	f.client.ActingAs(&f.user).WithoutRedirects().Upload(path, values, slipFile).AssertStatus(302)
	scope := ledger.PaymentProofScope{PropertyID: f.prop.ID, GroupID: group.ID}
	rows, err := ledger.PaymentProofs(ctx, scope)
	if err != nil || len(rows) != 1 {
		t.Fatalf("expected one proof: %v, %v", rows, err)
	}
	id := rows[0].ID
	f.client.ActingAs(&f.user).Get(fmt.Sprintf("%s/payment-proofs/%d/file", f.bookingURL(otherGroup), id)).AssertNotFound()
	if err := ledger.RejectPaymentProof(ctx, &f.staff, scope, id, "Transfer was not received"); err != nil {
		t.Fatal(err)
	}
	f.client.ActingAs(&f.user).Get(f.bookingURL(group) + "/payments").
		AssertOK().AssertInertia("Portal/Booking").AssertSee("Transfer was not received")
	f.client.AssertDatabaseEmpty("payments")
}
