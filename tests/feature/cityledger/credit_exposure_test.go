package cityledger_test

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/numeric"

	"app/actions/ledger"
	"app/database/factories"
	"app/models"
)

func TestCreditExposureNetAR(t *testing.T) {
	f := setupAr(t, "")
	method := f.paymentMethod(t, models.MethodBankTransfer, true, false)
	invoice := f.arInvoice(t, "400.00", "")
	payment := reportPayment(t, f, method.ID, "150.00", "2026-10-05")
	assertAmount(t, "open AR before allocation", f.exposure(t).OpenAR, "250.00")
	reportAllocation(f, payment.ID, invoice.ID, "150.00")
	assertAmount(t, "open AR after allocation", f.exposure(t).OpenAR, "250.00")

	f.arInvoice(t, "100.00", "")
	f.arInvoice(t, "999.00", "", func(a *models.ArInvoice) { a.Status = models.ArInvoiceVoid })
	reportPayment(t, f, method.ID, "777.00", "2026-10-05", voidReportPayment(f))
	assertAmount(t, "open AR", f.exposure(t).OpenAR, "350.00")
	reportPayment(t, f, method.ID, "5000.00", "2026-10-05")
	assertAmount(t, "open AR floor", f.exposure(t).OpenAR, "0.00")
}

func TestCreditExposureOpenFolios(t *testing.T) {
	f := setupAr(t, "300.00")
	active := f.stay(t, models.StayConfirmed)
	for i, tc := range []struct {
		amount string
		folio  models.FolioStatus
		stay   models.StayStatus
	}{
		{"-50.00", models.FolioOpen, models.StayConfirmed},
		{"900.00", models.FolioClosed, models.StayConfirmed},
		{"900.00", models.FolioVoided, models.StayConfirmed},
		{"900.00", models.FolioOpen, models.StayCancelled},
		{"900.00", models.FolioOpen, models.StayCheckedOut},
	} {
		group := f.group
		group.ID, group.Reference = 0, fmt.Sprintf("CREDIT-%d", i)
		mustArCreate(t, f.client, &group)
		creditTestStay(t, f, active, group.ID, tc.stay, group.Reference+"-stay")
		folio := models.Folio{PropertyID: f.prop.ID, MasterStayGroupID: &group.ID, PayerCompanyID: &f.company.ID,
			Number: group.Reference, Status: tc.folio}
		mustArCreate(t, f.client, &folio)
		f.line(t, folio, tc.amount, nil)
	}
	f.line(t, f.thirdParty(t), "100.00", nil)
	assertAmount(t, "open folios", f.exposure(t).OpenFolios, "2200.00")
}

func TestCreditExposureSettlement(t *testing.T) {
	f := setupAr(t, "200.00")
	f.stay(t, models.StayCheckedOut)
	f.arInvoice(t, "800.00", "")
	f.exec(t, "update companies set credit_limit = 1000 where id = ?", f.company.ID)
	before := f.exposure(t)
	assertAmount(t, "before open AR", before.OpenAR, "800.00")
	assertAmount(t, "before open folios", before.OpenFolios, "200.00")
	assertAmount(t, "before exposure", before.Exposure, "1000.00")
	f.invoice(t, f.folio)
	after := f.exposure(t)
	assertAmount(t, "after open AR", after.OpenAR, "1000.00")
	assertAmount(t, "after open folios", after.OpenFolios, "0.00")
	assertAmount(t, "after exposure", after.Exposure, "1000.00")
}

func TestCreditExposureAndCheck(t *testing.T) {
	f := setupAr(t, "250.00")
	f.arInvoice(t, "400.00", "")
	f.exec(t, "update companies set credit_limit = 1000 where id = ?", f.company.ID)
	figures := f.exposure(t)
	assertAmount(t, "exposure", figures.Exposure, "650.00")
	assertAmount(t, "headroom", *figures.Headroom, "350.00")

	f.arInvoice(t, "500.00", "")
	f.line(t, f.folio, "-250.00", nil)
	figures = f.exposure(t)
	assertAmount(t, "exposure", figures.Exposure, "900.00")
	for _, tc := range []struct{ amount, overBy string }{
		{"0.00", "0.00"}, {"100.00", "0.00"}, {"100.01", "0.01"}, {"350.00", "250.00"},
	} {
		check := figures.Check(numeric.MustParse(tc.amount))
		assertAmount(t, "over by for "+tc.amount, check.OverBy, tc.overBy)
	}
	f.exec(t, "update companies set credit_limit = null where id = ?", f.company.ID)
	f.arInvoice(t, "999999.00", "")
	figures = f.exposure(t)
	if figures.Limit != nil || figures.Headroom != nil || figures.OverLimit {
		t.Fatalf("unexpected figures for unlimited company: %+v", figures)
	}
	assertAmount(t, "unlimited company over by", figures.Check(numeric.MustParse("5000.00")).OverBy, "0.00")
}

func TestCreditExposureBatchAndCompanyBadges(t *testing.T) {
	var queries atomic.Int64
	f := setupAr(t, "100.00", laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.QueryListener = func(context.Context, db.ExecutedQuery) { queries.Add(1) }
	}))
	f.exec(t, "update companies set name = 'Fine', credit_limit = 1000 where id = ?", f.company.ID)
	f.arInvoice(t, "400.00", "")
	other := f
	other.company = f.client.Create(factories.Company.For("property", f.prop), func(c *models.Company) {
		c.Name, c.CreditLimit = "Over", new(numeric.MustParse("100.00"))
	})
	other.arInvoice(t, "250.00", "")
	foreign := f.client.Create(factories.Company)
	ctx := f.client.Context()
	one := f.exposure(t)
	queries.Store(0)
	batch, err := ledger.CompanyCreditExposures(ctx, f.prop.ID, []int64{f.company.ID, other.company.ID, foreign.ID})
	if err != nil || len(batch) != 2 || queries.Load() != 1 {
		t.Fatalf("batch exposure: %+v, %v, queries %d", batch, err, queries.Load())
	}
	assertAmount(t, "batch parity", batch[f.company.ID].Exposure, one.Exposure.String())
	assertAmount(t, "over limit exposure", batch[other.company.ID].Exposure, "250.00")
	url := "/p/" + f.prop.Code + "/finance/city-ledger/companies"
	client := f.client.ActingAs(&f.actor)
	client.Get(url).AssertInertia("Finance/CityLedger/Companies/Index").
		AssertProp("companies.0.overLimit", false).AssertProp("companies.1.overLimit", true)
	client.Get(fmt.Sprintf("%s/%d/credit", url, other.company.ID)).AssertInertia("Finance/CityLedger/Companies/Show").
		AssertProp("company.credit.overLimit", true).AssertProp("company.credit.headroom", "-150.00")
}

func (f arFixture) exposure(t *testing.T) ledger.CreditExposure {
	t.Helper()
	exposure, err := ledger.CompanyCreditExposure(f.client.Context(), f.prop.ID, f.company.ID)
	if err != nil {
		t.Fatal(err)
	}
	return exposure
}

func assertAmount(t *testing.T, label string, got numeric.Decimal, want string) {
	t.Helper()
	if got.Round(2).String() != want {
		t.Errorf("%s = %s, want %s", label, got, want)
	}
}
