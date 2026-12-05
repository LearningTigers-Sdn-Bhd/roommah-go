package einvoice_test

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/numeric"

	"app/actions/einvoice"
	"app/database/factories"
	"app/features"
	"app/integrations/myinvois"
	"app/models"
	"app/services"
	"app/tests"
	"app/tests/fixtures"
)

const sandbox = "https://myinvois.example.test"

var today = time.Date(2026, 12, 5, 4, 30, 0, 0, time.UTC)

type invoiceFixture struct {
	Client      *laraveltest.Client
	HTTP        *httpclienttest.Fake
	Property    models.Property
	Owner       models.User
	Stay        models.Stay
	Folio       models.Folio
	Certificate *rsa.PublicKey
}

func invoiceSetup(t *testing.T) invoiceFixture {
	t.Helper()
	client := tests.New(t)
	client.TravelTo(today)
	fake := httpclienttest.New(client).PreventStrayRequests()
	services.From(client.Context()).MyInvois = myinvois.NewHTTPGateway("", sandbox)
	fx := fixtures.CreateStayFixture(client)
	if err := feature.For(&fx.Prop).Activate(client.Context(), features.EInvoicing); err != nil {
		t.Fatal(err)
	}
	cert, key, public := signingPair(t)
	input := einvoice.SettingsInput{Enabled: true, Sandbox: true, Consolidate: true,
		ClientID: "test-client", Secret: "test-secret", Certificate: cert, SigningKey: key, MSIC: "55101",
		SupplierName: "Test Accommodation", SupplierTIN: "C12345678900", SupplierBRN: "202601234567",
		SupplierStreet: "1 Test Street", SupplierCity: "Kuching", SupplierPostcode: "93000", SupplierState: "Sarawak",
		SupplierEmail: "property@example.test", SupplierPhone: "+6082123456", SSTNumber: "SST-TEST", TourismTaxNumber: "TTX-TEST"}
	if err := einvoice.SaveSettings(client.Context(), &fx.Prop, &fx.User, input); err != nil {
		t.Fatal(err)
	}
	stay, folio := closedSale(t, client, fx, numeric.FromInt(350), today)
	if err := einvoice.SetGuestTaxDetails(client.Context(), &fx.Prop, &fx.User, stay.GuestID, einvoice.GuestTaxInput{
		TIN: "IG12345678901", DocumentType: models.DocMyKad, DocumentNumber: "800101135555",
		Street: "2 Test Street", City: "Kuching", Country: "MY", Region: "Sarawak", Postcode: "93000",
	}); err != nil {
		t.Fatal(err)
	}
	fake.Respond(sandbox+"/connect/token", httpclienttest.JSON(map[string]any{"access_token": "test-token", "expires_in": 3600}))
	return invoiceFixture{client, fake, fx.Prop, fx.User, stay, folio, public}
}

func signingPair(t *testing.T) (string, string, *rsa.PublicKey) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	profile := &x509.Certificate{SerialNumber: big.NewInt(42), Subject: pkix.Name{CommonName: "Test supplier", Country: []string{"MY"}},
		NotBefore: today.Add(-time.Hour), NotAfter: today.Add(24 * time.Hour), KeyUsage: x509.KeyUsageDigitalSignature}
	der, err := x509.CreateCertificate(rand.Reader, profile, profile, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})),
		string(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})), &key.PublicKey
}

func closedSale(t *testing.T, client *laraveltest.Client, fx fixtures.StayFixture, amount numeric.Decimal, when time.Time) (models.Stay, models.Folio) {
	t.Helper()
	guest := client.Create(factories.Guest.For("property", fx.Prop), func(g *models.Guest) {
		g.Email = new("buyer@example.test")
		g.NationalityCode = new("MY")
	})
	stay := client.Create(factories.Stay.For("property", fx.Prop).For("unit_type", fx.UnitType).
		For("unit", fx.UnitA).For("rate_plan", fx.Plan).For("guest", guest), func(s *models.Stay) {
		s.Status = models.StayCheckedOut
		s.UnitID = nil
	})
	folio := client.Create(factories.Folio.For("property", fx.Prop).For("stay", stay), func(f *models.Folio) {
		f.Status, f.ClosedAt = models.FolioClosed, &when
	})
	client.Create(factories.FolioLine.For("folio", folio), func(l *models.FolioLine) { l.Amount, l.UnitAmount = amount, amount })
	return stay, folio
}

func taxLine(t *testing.T, f invoiceFixture, code string, rateType models.TaxRateType, rate, amount string) {
	t.Helper()
	tax := f.Client.Create(factories.Tax.For("property", f.Property), func(t *models.Tax) {
		t.Code, t.RateType, t.Rate = code, rateType, numeric.MustParse(rate)
	})
	lineID, err := db.SelectOne[int64](f.Client.Context(), "select id from folio_lines where folio_id = ? and kind = 'charge'", f.Folio.ID)
	if err != nil {
		t.Fatal(err)
	}
	f.Client.Create(factories.FolioLine.For("folio", f.Folio), func(l *models.FolioLine) {
		l.Kind, l.TaxID, l.ParentLineID = models.TransactionTax, &tax.ID, &lineID
		l.Amount = numeric.MustParse(amount)
		l.UnitAmount = l.Amount
	})
}
