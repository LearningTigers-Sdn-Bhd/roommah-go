package commissions_test

import (
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/actions/commissions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestPaidVoucherKeepsItsEntriesAndLaterCorrectionsUseNextCycle(t *testing.T) {
	b := newDirectBooking(t)
	owner := b.client.Create(factories.OwnerOf(b.property))
	charge := b.charge(t, "200.00", nil)
	b.record(t)
	cutoff := date.Date{Year: 2026, Month: 10, Day: 15}
	if err := commissions.GenerateVoucher(b.ctx(), b.property.ID, cutoff); err != nil {
		t.Fatal(err)
	}
	v := b.voucher(t, cutoff)
	if v.Amount.String() != "180.00" || v.DueOn.String() != "2026-11-02" {
		t.Fatalf("unexpected first voucher: %+v", v)
	}
	if err := commissions.SavePayoutAccount(b.ctx(), b.property.ID, &owner, "Bank", "Property", "12345678"); err != nil {
		t.Fatal(err)
	}
	if err := commissions.ApproveVoucher(b.ctx(), b.property.ID, v.ID, &owner); err != nil {
		t.Fatal(err)
	}
	if err := commissions.PayVoucher(b.ctx(), b.property.ID, v.ID, &owner, cutoff, "TRANSFER"); err != nil {
		t.Fatal(err)
	}
	b.charge(t, "-200.00", &charge.ID)
	b.charge(t, "100.00", nil)
	b.record(t)
	if err := commissions.GenerateVoucher(b.ctx(), b.property.ID, cutoff); err != nil {
		t.Fatal(err)
	}
	entries := b.entries(t)
	if entries[2].PayoutVoucherID != nil || entries[3].PayoutVoucherID != nil {
		t.Fatal("later revenue changes were attached to the paid cycle")
	}
	next := cutoff.AddMonths(1)
	if err := commissions.GenerateVoucher(b.ctx(), b.property.ID, next); err != nil {
		t.Fatal(err)
	}
	if v := b.voucher(t, next); v.Amount.String() != "10.00" || v.Status != models.VoucherDraft {
		t.Fatalf("unexpected next voucher: %+v", v)
	}
	if v := b.voucher(t, cutoff); v.Amount.String() != "180.00" || v.Status != models.VoucherPaid {
		t.Fatalf("paid voucher changed: %+v", v)
	}
	pdf := b.client.ActingAs(&owner).Get(fmt.Sprintf("/p/%s/finance/payouts/vouchers/%d?format=pdf", b.property.Code, v.ID)).AssertOK()
	if !strings.HasPrefix(pdf.Body, "%PDF-") {
		t.Fatal("expected the paid voucher as a PDF")
	}
}

func (b directBooking) voucher(t *testing.T, cutoff date.Date) models.PayoutVoucher {
	t.Helper()
	voucher, err := model.Query[models.PayoutVoucher]().WhereEq("property_id", b.property.ID).WhereEq("period_end", cutoff).First(b.ctx())
	if err != nil {
		t.Fatal(err)
	}
	return voucher
}

func TestStaffPayoutsHideAnotherPropertyVoucher(t *testing.T) {
	b := newDirectBooking(t)
	own := b.client.Create(factories.OwnerOf(b.property))
	b.charge(t, "200.00", nil)
	b.record(t)
	cutoff := date.Date{Year: 2026, Month: 10, Day: 15}
	if err := commissions.GenerateVoucher(b.ctx(), b.property.ID, cutoff); err != nil {
		t.Fatal(err)
	}
	other := b.client.Create(factories.Property)
	otherOwner := b.client.Create(factories.OwnerOf(other))
	v := b.voucher(t, cutoff)
	b.client.ActingAs(&own).Get(fmt.Sprintf("/p/%s/finance/payouts/vouchers/%d", other.Code, v.ID)).AssertNotFound()
	b.client.ActingAs(&otherOwner).Get(fmt.Sprintf("/p/%s/finance/payouts/vouchers/%d", other.Code, v.ID)).AssertNotFound()
	b.client.ActingAs(&own).Get(fmt.Sprintf("/p/%s/finance/payouts/vouchers/%d", b.property.Code, v.ID)).AssertNotFound()
}

func TestEmptyPropertyHasNoVoucher(t *testing.T) {
	client := tests.New(t)
	p := client.Create(factories.Property)
	if err := commissions.GenerateVoucher(client.Context(), p.ID, date.Date{Year: 2026, Month: 10, Day: 15}); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseMissing("payout_vouchers", map[string]any{"property_id": p.ID})
}
