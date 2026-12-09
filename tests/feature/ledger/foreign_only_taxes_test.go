package ledger_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/ledger"
	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

type foreignTaxEnv struct {
	client *laraveltest.Client
	f      fixtures.StayFixture
	ttx    models.Tax
}

func setupForeignTaxEnv(t *testing.T, country string) foreignTaxEnv {
	t.Helper()
	client := tests.New(t)
	f := fixtures.CreateStayFixture(client)
	ctx := client.Context()
	if _, err := db.Exec(ctx, "update properties set country_code = ? where id = ?", country, f.Prop.ID); err != nil {
		t.Fatal(err)
	}
	f.Prop.CountryCode = country
	if _, err := db.Exec(ctx, "delete from taxes where property_id = ?", f.Prop.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "update rate_plans set nightly_rate = 100.00 where id = ?", f.Plan.ID); err != nil {
		t.Fatal(err)
	}
	f.Plan.NightlyRate = numeric.MustParse("100.00")
	ttx := models.Tax{
		PropertyID: f.Prop.ID, Name: "Tourism tax", Code: "TTX",
		RateType: models.TaxRateFlat, Rate: numeric.MustParse("10.00"),
		ForeignGuestsOnly: true, CollectAtCheckIn: true, CanBeWaived: true, Enabled: true,
	}
	if err := model.Create(ctx, &ttx); err != nil {
		t.Fatal(err)
	}
	fixtures.LinkTax(t, client, f.Prop.ID, ttx.ID, "unit_revenue")
	return foreignTaxEnv{client: client, f: f, ttx: ttx}
}

func (e foreignTaxEnv) createStayWithNationality(t *testing.T, unitID int64, nationality *string) (models.Stay, models.Guest) {
	t.Helper()
	ctx := e.client.Context()
	guest := e.client.Create(factories.Guest.For("property", e.f.Prop), func(g *models.Guest) {
		g.NationalityCode = nationality
	})
	stay, err := ledger.CreateStay(ctx, &e.f.Prop, &e.f.User, ledger.CreateStayInput{
		UnitTypeID: e.f.UnitType.ID, UnitID: &unitID, RatePlanID: e.f.Plan.ID,
		GuestID: &guest.ID, ArrivalDate: e.f.Prop.BusinessDate,
		DepartureDate: e.f.Prop.BusinessDate.AddDays(2), Adults: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	return stay, guest
}

func TestIsForeignNationalityMatchesEstatellMatrix(t *testing.T) {
	cases := []struct {
		code    *string
		country string
		want    bool
	}{
		{new("SG"), "MY", true},
		{new("my"), "MY", false},
		{new(" MY "), "my", false},
		{new(""), "MY", false},
		{nil, "MY", false},
		{new("MY"), "TH", true},
		{new("th"), "TH", false},
	}
	for _, tc := range cases {
		if got := ledger.IsForeignNationality(tc.code, tc.country); got != tc.want {
			t.Fatalf("IsForeignNationality(%v, %q) = %v, want %v", tc.code, tc.country, got, tc.want)
		}
	}
}

func TestForeignOnlyTaxSkipsDomesticAndChargesForeignOnStaffStay(t *testing.T) {
	env := setupForeignTaxEnv(t, "MY")
	ctx := env.client.Context()

	localStay, _ := env.createStayWithNationality(t, env.f.UnitA.ID, new("my"))
	resLocal, err := ledger.PostNightCharge(ctx, &env.f.Prop, &env.f.User, localStay.ID, new(env.f.Prop.BusinessDate))
	if err != nil {
		t.Fatal(err)
	}
	if len(resLocal.Lines) != 1 || folioBalance(t, env.client, resLocal.Folio.ID) != "100.00" {
		t.Fatalf("domestic stay lines=%d balance=%s, want 1 line and 100.00", len(resLocal.Lines), folioBalance(t, env.client, resLocal.Folio.ID))
	}

	foreignStay, _ := env.createStayWithNationality(t, env.f.UnitB.ID, new("sg"))
	resForeign, err := ledger.PostNightCharge(ctx, &env.f.Prop, &env.f.User, foreignStay.ID, new(env.f.Prop.BusinessDate))
	if err != nil {
		t.Fatal(err)
	}
	if len(resForeign.Lines) != 2 || folioBalance(t, env.client, resForeign.Folio.ID) != "110.00" {
		t.Fatalf("foreign stay lines=%d balance=%s, want 2 lines and 110.00", len(resForeign.Lines), folioBalance(t, env.client, resForeign.Folio.ID))
	}
}

func TestForeignOnlyTaxFollowsPropertyCountry(t *testing.T) {
	env := setupForeignTaxEnv(t, "TH")
	ctx := env.client.Context()

	localStay, _ := env.createStayWithNationality(t, env.f.UnitA.ID, new("th"))
	if taxes, err := ledger.TaxesForStay(ctx, &env.f.Prop, localStay); err != nil || len(taxes) != 0 {
		t.Fatalf("TH guest at TH property taxes=%d err=%v, want 0", len(taxes), err)
	}
	myStay, _ := env.createStayWithNationality(t, env.f.UnitB.ID, new("MY"))
	if taxes, err := ledger.TaxesForStay(ctx, &env.f.Prop, myStay); err != nil || len(taxes) != 1 {
		t.Fatalf("MY guest at TH property taxes=%d err=%v, want 1", len(taxes), err)
	}
}

func TestUnknownNationalityRefusesPostingAndCheckInUntilSet(t *testing.T) {
	env := setupForeignTaxEnv(t, "MY")
	ctx := env.client.Context()

	stay, guest := env.createStayWithNationality(t, env.f.UnitA.ID, nil)
	if _, err := ledger.PostNightCharge(ctx, &env.f.Prop, &env.f.User, stay.ID, new(env.f.Prop.BusinessDate)); !errors.Is(err, ledger.ErrNationalityRequired) {
		t.Fatalf("PostNightCharge err = %v, want ErrNationalityRequired", err)
	}
	env.client.AssertDatabaseCount("folio_lines", 0)
	env.client.AssertDatabaseCount("folios", 0)

	if _, err := ledger.TransitionStayStatus(ctx, &env.f.Prop, &env.f.User, stay.ID, models.StayCheckedIn); !errors.Is(err, ledger.ErrNationalityRequired) {
		t.Fatalf("check-in err = %v, want ErrNationalityRequired", err)
	}
	fresh, err := model.Find[models.Stay](ctx, stay.ID)
	if err != nil || fresh.Status != models.StayConfirmed {
		t.Fatalf("stay status = %s (%v), want confirmed", fresh.Status, err)
	}

	if _, err := db.Exec(ctx, "update guests set nationality_code = 'SG' where id = ?", guest.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.TransitionStayStatus(ctx, &env.f.Prop, &env.f.User, stay.ID, models.StayCheckedIn); err != nil {
		t.Fatalf("check-in after nationality set failed: %v", err)
	}
}

func TestCheckInNationalityGateIgnoresDisabledForeignTax(t *testing.T) {
	env := setupForeignTaxEnv(t, "MY")
	ctx := env.client.Context()
	if _, err := db.Exec(ctx, "update taxes set enabled = false where id = ?", env.ttx.ID); err != nil {
		t.Fatal(err)
	}
	stay, _ := env.createStayWithNationality(t, env.f.UnitA.ID, nil)
	if _, err := ledger.TransitionStayStatus(ctx, &env.f.Prop, &env.f.User, stay.ID, models.StayCheckedIn); err != nil {
		t.Fatalf("check-in with disabled foreign tax failed: %v", err)
	}
}

func TestBookingHoldForeignGuestAnswerStillWinsOverGuestNationality(t *testing.T) {
	env := setupForeignTaxEnv(t, "MY")
	ctx := env.client.Context()

	localWithForeignHold, _ := env.createStayWithNationality(t, env.f.UnitA.ID, new("MY"))
	holdA := models.BookingHold{
		PropertyID: env.f.Prop.ID, UnitID: env.f.UnitA.ID, UnitTypeID: env.f.UnitType.ID,
		RatePlanID: env.f.Plan.ID, TokenDigest: "tok-foreign-wins", Status: models.BookingConfirmed,
		ArrivalDate: localWithForeignHold.ArrivalDate, DepartureDate: localWithForeignHold.DepartureDate,
		Adults: 2, Total: numeric.MustParse("220.00"), DueNow: numeric.MustParse("200.00"),
		QuoteVersion: "v1", ForeignGuest: true, ExpiresAt: time.Now().Add(time.Hour), StayID: &localWithForeignHold.ID,
	}
	if err := model.Create(ctx, &holdA); err != nil {
		t.Fatal(err)
	}
	if taxes, err := ledger.TaxesForStay(ctx, &env.f.Prop, localWithForeignHold); err != nil || len(taxes) != 1 {
		t.Fatalf("hold foreign=true taxes=%d err=%v, want 1", len(taxes), err)
	}

	foreignWithLocalHold, _ := env.createStayWithNationality(t, env.f.UnitB.ID, new("SG"))
	holdB := models.BookingHold{
		PropertyID: env.f.Prop.ID, UnitID: env.f.UnitB.ID, UnitTypeID: env.f.UnitType.ID,
		RatePlanID: env.f.Plan.ID, TokenDigest: "tok-local-wins", Status: models.BookingConfirmed,
		ArrivalDate: foreignWithLocalHold.ArrivalDate, DepartureDate: foreignWithLocalHold.DepartureDate,
		Adults: 2, Total: numeric.MustParse("200.00"), DueNow: numeric.MustParse("200.00"),
		QuoteVersion: "v1", ForeignGuest: false, ExpiresAt: time.Now().Add(time.Hour), StayID: &foreignWithLocalHold.ID,
	}
	if err := model.Create(ctx, &holdB); err != nil {
		t.Fatal(err)
	}
	if taxes, err := ledger.TaxesForStay(ctx, &env.f.Prop, foreignWithLocalHold); err != nil || len(taxes) != 0 {
		t.Fatalf("hold foreign=false taxes=%d err=%v, want 0", len(taxes), err)
	}
}

func TestForeignOnlyTaxWaiverRefusesDomesticAndAllowsUnknownOrForeign(t *testing.T) {
	env := setupForeignTaxEnv(t, "MY")
	ctx := env.client.Context()
	waiver := ledger.TaxWaiverInput{TaxIDs: []int64{env.ttx.ID}, Reason: models.TaxGuestReceipt, Reference: "TTX-1"}

	localStay, _ := env.createStayWithNationality(t, env.f.UnitA.ID, new("MY"))
	if _, err := ledger.WaiveStayTax(ctx, &env.f.Prop, &env.f.User, localStay.ID, waiver); !errors.Is(err, ledger.ErrWaiverTaxes) {
		t.Fatalf("domestic waiver err = %v, want ErrWaiverTaxes", err)
	}

	unknownStay, _ := env.createStayWithNationality(t, env.f.UnitB.ID, nil)
	if _, err := ledger.WaiveStayTax(ctx, &env.f.Prop, &env.f.User, unknownStay.ID, waiver); err != nil {
		t.Fatalf("unknown nationality waiver failed: %v", err)
	}
}

func TestCheckedOutPrimaryGuestChangeWarnsWithoutMutatingLedger(t *testing.T) {
	env := setupForeignTaxEnv(t, "MY")
	ctx := env.client.Context()

	stay, _ := env.createStayWithNationality(t, env.f.UnitA.ID, new("MY"))
	res, err := ledger.PostNightCharge(ctx, &env.f.Prop, &env.f.User, stay.ID, new(env.f.Prop.BusinessDate))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "update stays set status = 'checked_out' where id = ?", stay.ID); err != nil {
		t.Fatal(err)
	}
	foreignGuest := env.client.Create(factories.Guest.For("property", env.f.Prop), func(g *models.Guest) {
		g.NationalityCode = new("SG")
	})

	changed, err := ledger.ChangeStayGuestsWithWarning(ctx, &env.f.Prop, &env.f.User, stay.ID, foreignGuest.ID, []int64{foreignGuest.ID})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(changed.TaxWarning, "Tourism tax") || !strings.Contains(changed.TaxWarning, "MY") {
		t.Fatalf("unexpected tax warning: %q", changed.TaxWarning)
	}
	env.client.AssertDatabaseCount("folio_lines", len(res.Lines))
	if got := folioBalance(t, env.client, res.Folio.ID); got != "100.00" {
		t.Fatalf("folio balance = %s, want 100.00 (immutable ledger)", got)
	}
}
