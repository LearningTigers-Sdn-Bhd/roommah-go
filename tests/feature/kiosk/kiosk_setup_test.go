package kiosk_test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/kiosk"
	"app/actions/ledger"
	"app/database/factories"
	"app/features"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

type kioskEnv struct {
	client *laraveltest.Client
	f      fixtures.StayFixture
	token  string
	kiosk  models.Kiosk
	now    time.Time
}

func setupKioskEnv(t *testing.T, with ...laraveltest.Option) kioskEnv {
	t.Helper()
	client := tests.New(t, with...)
	f := fixtures.CreateStayFixture(client)
	ctx := client.Context()

	loc, _ := time.LoadLocation("Asia/Kuala_Lumpur")
	biz := f.Prop.BusinessDate
	now := time.Date(biz.Year, time.Month(biz.Month), biz.Day, 16, 0, 0, 0, loc)
	client.TravelTo(now)

	if err := feature.For(&f.Prop).Activate(ctx, features.Kiosks); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "insert into business_dates (property_id, date, status, opened_at) values (?, ?, 'open', ?) on conflict do nothing",
		f.Prop.ID, biz, now.Add(-6*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := ledger.SeedDefaultRegistrationTerms(ctx, &f.Prop); err != nil {
		t.Fatal(err)
	}

	created, err := kiosk.CreatePairing(ctx, &f.Prop, &f.User, "Lobby Kiosk")
	if err != nil {
		t.Fatal(err)
	}
	paired, err := kiosk.Pair(ctx, created.PairingCode, new("Kiosk-01"))
	if err != nil {
		t.Fatal(err)
	}
	dev, err := model.Find[models.Kiosk](ctx, created.Kiosk.ID)
	if err != nil {
		t.Fatal(err)
	}
	return kioskEnv{client: client, f: f, token: paired.Token, kiosk: dev, now: now}
}

func (e kioskEnv) pairSecondKiosk(t *testing.T, name string) (models.Kiosk, string) {
	t.Helper()
	ctx := e.client.Context()
	created, err := kiosk.CreatePairing(ctx, &e.f.Prop, &e.f.User, name)
	if err != nil {
		t.Fatal(err)
	}
	paired, err := kiosk.Pair(ctx, created.PairingCode, new(name+"-hw"))
	if err != nil {
		t.Fatal(err)
	}
	dev, err := model.Find[models.Kiosk](ctx, created.Kiosk.ID)
	if err != nil {
		t.Fatal(err)
	}
	return dev, paired.Token
}

func (e kioskEnv) createStay(t *testing.T, arrival, departure date.Date, unitID *int64, guestName string, nationality *string) (models.Stay, models.Guest) {
	t.Helper()
	ctx := e.client.Context()
	guest := e.client.Create(factories.Guest.For("property", e.f.Prop), func(g *models.Guest) {
		g.Name = guestName
		g.NationalityCode = nationality
	})
	stay, err := ledger.CreateStay(ctx, &e.f.Prop, &e.f.User, ledger.CreateStayInput{
		UnitTypeID:    e.f.UnitType.ID,
		UnitID:        unitID,
		RatePlanID:    e.f.Plan.ID,
		GuestID:       &guest.ID,
		ArrivalDate:   arrival,
		DepartureDate: departure,
		Adults:        2,
	})
	if err != nil {
		t.Fatal(err)
	}
	return stay, guest
}

func (e kioskEnv) addForeignTourismTax(t *testing.T, amount string) models.Tax {
	t.Helper()
	ctx := e.client.Context()
	tax := models.Tax{
		PropertyID: e.f.Prop.ID, Name: "Tourism tax", Code: "TTX",
		RateType: models.TaxRateFlat, Rate: numeric.MustParse(amount),
		ForeignGuestsOnly: true, CollectAtCheckIn: true, CanBeWaived: true, Enabled: true,
	}
	if err := model.Create(ctx, &tax); err != nil {
		t.Fatal(err)
	}
	fixtures.LinkTax(t, e.client, e.f.Prop.ID, tax.ID, "unit_revenue")
	return tax
}

func (e kioskEnv) recordCash(t *testing.T, stayID int64, amount string) {
	t.Helper()
	if _, err := ledger.RecordCashPayment(e.client.Context(), &e.f.Prop, &e.f.User, stayID, ledger.RecordPaymentInput{
		Purpose: models.PurposeAdvance, Amount: numeric.MustParse(amount),
	}); err != nil {
		t.Fatal(err)
	}
}

func sampleSignaturePNG(t *testing.T) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	img.Set(1, 1, color.Black)
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(buf.Bytes())
}

func decodeBody[T any](t *testing.T, body string) T {
	t.Helper()
	var out T
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatalf("invalid json %q: %v", body, err)
	}
	return out
}
