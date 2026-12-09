package guestapp_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/actions/guestapp"
	"app/actions/inventory"
	"app/actions/kiosk"
	"app/actions/ledger"
	"app/mails"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestConciergeWalkInBooksNamedGuestAtRM100PerNight(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).PreventStrayRequests()
	emails := mailtest.New(client)
	fx := walkInFixture(t, client, "0.00")
	path := "/stay/" + fx.Prop.Code + "/walk-in"
	client.Get(path).AssertInertia("Guest/WalkIn").AssertProp("offers.0.total", "100.00")
	client.Get("/stay/"+fx.Prop.Code).AssertInertia("Guest/Lobby").AssertProp("walkInUrl", path)
	details := fmt.Sprintf("%s/details?unit_type_id=%d&nights=2&adults=2", path, fx.UnitType.ID)
	form := walkInDetails(t, client, details, "200.00")
	client.AssertDatabaseCount("stays", 0)
	client.AssertDatabaseCount("guests", 0)
	client.From(details).PostJSON(path, map[string]any{"search": form["search"]}).AssertUnprocessable().AssertInvalid("name")
	res := client.WithoutRedirects().PostJSON(path, form).AssertStatus(302)
	link := res.Header.Get("Location")
	client.Get(link).AssertInertia("Guest/Concierge").AssertProp("concierge.stay.guestName", "Aisha Rahman").
		AssertProp("concierge.folio.projectedTotal", "200.00")
	client.PostJSON(path, form).AssertRedirect(link)
	client.AssertDatabaseCount("stays", 1)
	client.AssertDatabaseCount("guests", 1)
	emails.AssertQueued(func(m mails.BookingConfirmation, msg mail.QueuedEmail) bool {
		return msg.HasTo("aisha@example.test") && m.ActionURL == link
	})
}

func TestConciergeWalkInGatePropertyScopeAndUnpaidHoldExpiry(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	fx := walkInFixture(t, client, "100.00")
	path := "/stay/" + fx.Prop.Code + "/walk-in"
	details := fmt.Sprintf("%s/details?unit_type_id=%d", path, fx.UnitType.ID)
	other := walkInFixture(t, client, "0.00")
	client.Get(fmt.Sprintf("/stay/%s/walk-in/details?unit_type_id=%d", other.Prop.Code, fx.UnitType.ID)).AssertNotFound()
	form := walkInDetails(t, client, details, "100.00")
	client.PostJSON("/stay/"+other.Prop.Code+"/walk-in", form).AssertNotFound()
	if _, err := guestapp.SaveConciergeSettings(client.Context(), &other.Prop, &other.User, guestapp.ConciergeSettingsInput{
		WalkInEnabled: new(false),
	}); err != nil {
		t.Fatal(err)
	}
	client.Get("/stay/" + other.Prop.Code + "/walk-in").AssertNotFound()
	client.PostJSON("/stay/"+other.Prop.Code+"/walk-in", form).AssertNotFound()

	res := client.WithoutRedirects().PostJSON(path, form).AssertStatus(302)
	link := res.Header.Get("Location")
	client.Get(link).AssertInertia("Guest/Concierge").AssertProp("actions.amountDue", "100.00")
	stay, err := model.Query[models.Stay]().WhereEq("property_id", fx.Prop.ID).First(client.Context())
	if err != nil || stay.KioskWalkInExpiresAt == nil {
		t.Fatalf("expected a held walk-in, error %v", err)
	}
	emails.AssertQueuedTimes[mails.BookingConfirmation](0)
	client.Travel(11 * time.Minute)
	if err := kiosk.ReleaseExpiredWalkInHolds(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("stays", db.Values{"id": stay.ID, "status": models.StayCancelled})
	client.Get(link).AssertStatus(410)
	client.Get(path).AssertInertia("Guest/WalkIn").AssertProp("offers.0.total", "100.00")
}

func TestConciergeDayUseWalkInPricesRM60AndRM80AndRejectsDirtyUnits(t *testing.T) {
	client := tests.New(t)
	fx := walkInFixture(t, client, "0.00")
	ctx := client.Context()
	client.TravelTo(fx.Prop.BusinessDate.In(core.PropertyLocation(ctx, fx.Prop.ID)).Add(15*time.Hour + 2*time.Minute))
	plan, err := inventory.CreateRatePlan(ctx, &fx.Prop, nil, inventory.RatePlanInput{
		Name: "Day use", PricingBasis: models.PricingDayUse, UnitTypeIDs: []int64{fx.UnitType.ID},
		DayUse: inventory.DayUseRateSettings{MinHours: new(2), MaxHours: new(6)},
	})
	if err != nil {
		t.Fatal(err)
	}
	for index, amount := range []int64{60, 80} {
		err := inventory.SaveHourPrice(ctx, &fx.Prop, nil, plan.ID, inventory.HourPriceInput{
			UnitTypeID: fx.UnitType.ID, From: fx.Prop.BusinessDate, Until: fx.Prop.BusinessDate,
			Hours: index + 2, Amount: numeric.FromInt(amount),
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	path := "/stay/" + fx.Prop.Code + "/walk-in"
	client.Get(path+"?day_use=true").AssertInertia("Guest/WalkIn").AssertProp("search.start_time", "15:00").
		AssertProp("offers.0.total", "60.00")
	client.Get(path+"?day_use=true&hours=3").AssertInertia("Guest/WalkIn").AssertProp("offers.0.total", "80.00")
	client.Get(path+"?day_use=true&start_time=14:30").AssertInertia("Guest/WalkIn").AssertProp("message", kiosk.ErrConciergeWalkInSearch.Error())
	fx.UnitB.HousekeepingStatus = models.HousekeepingDirty
	if err := model.Save(ctx, &fx.UnitB); err != nil {
		t.Fatal(err)
	}
	details := fmt.Sprintf("%s/details?day_use=true&unit_type_id=%d", path, fx.UnitType.ID)
	form := walkInDetails(t, client, details, "60.00")
	res := client.WithoutRedirects().PostJSON(path, form).AssertStatus(302)
	client.Get(res.Header.Get("Location")).AssertInertia("Guest/Concierge").AssertProp("concierge.stay.nights", 0)
	client.AssertDatabaseHas("stays", db.Values{"property_id": fx.Prop.ID, "unit_id": fx.UnitA.ID, "stay_type": models.StayDayUse, "day_use_amount": "60.00"})
	client.Get(path + "?day_use=true").AssertInertia("Guest/WalkIn").AssertPropMissing("offers.0")
}

func walkInFixture(t *testing.T, client *laraveltest.Client, deposit string) fixtures.StayFixture {
	t.Helper()
	fx := fixtures.CreateStayFixture(client)
	ctx := client.Context()
	now := fx.Prop.BusinessDate.In(core.PropertyLocation(ctx, fx.Prop.ID)).Add(16 * time.Hour)
	client.TravelTo(now)
	if _, err := db.Exec(ctx, "insert into business_dates (property_id, date, status, opened_at) values (?, ?, 'open', ?)",
		fx.Prop.ID, fx.Prop.BusinessDate, now.Add(-6*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := ledger.SeedPropertyDefaults(ctx, &fx.Prop); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "update taxes set enabled = false where property_id = ?", fx.Prop.ID); err != nil {
		t.Fatal(err)
	}
	fx.Plan.NightlyRate = numeric.FromInt(100)
	if err := model.Save(ctx, &fx.Plan); err != nil {
		t.Fatal(err)
	}
	_, err := guestapp.SaveConciergeSettings(ctx, &fx.Prop, &fx.User, guestapp.ConciergeSettingsInput{
		WalkInEnabled: new(true), SecurityDepositAmount: new(numeric.MustParse(deposit)),
	})
	if err != nil {
		t.Fatal(err)
	}
	return fx
}

func walkInDetails(t *testing.T, client *laraveltest.Client, path, total string) map[string]any {
	t.Helper()
	page := client.Get(path).AssertInertia("Guest/WalkInDetails").AssertProp("offer.total", total)
	return map[string]any{
		"search": page.Prop[kiosk.ConciergeWalkInSearch]("search"), "name": "Aisha Rahman", "phone": "+60123456789",
		"email": "aisha@example.test", "nationality": "MY", "key": page.Prop[string]("bookingKey"),
		"version": page.Prop[string]("offer.version"), "amount": "1.00",
	}
}
