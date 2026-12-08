package booking_test

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/feature"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/booking"
	"app/actions/inventory"
	"app/features"
	"app/models"
	"app/tests"
)

func TestBookingConcurrentHoldsForLastUnit(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 10, 12, 2, 0, 0, 0, time.UTC))
	ctx := bookingRaceDatabase(t, client.Context())
	prop, kind, plan := bookingRaceInventory(t, ctx)
	settings := models.BookingWebsiteSetting{PropertyID: prop.ID, Mode: models.BookingMicrosite,
		PaymentMode: models.GatewayTest, Published: true, DepositPercent: numeric.FromInt(100), Template: models.BookingClassic}
	if err := model.Create(ctx, &settings); err != nil {
		t.Fatal(err)
	}
	if err := feature.For(&prop).Activate(ctx, features.BookingEngine); err != nil {
		t.Fatal(err)
	}
	arrival, _ := date.Parse("2026-10-20")
	search := booking.BookingSearch{Arrival: arrival, Departure: arrival.AddDays(2), Adults: 2, Nationality: "MY"}
	quote, err := booking.QuoteBooking(ctx, &prop, settings, search, kind.ID, plan.ID)
	if err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	results := make(chan error, 2)
	for i := range 2 {
		go func() {
			<-start
			_, err := booking.CreateBookingHold(ctx, &prop, booking.CreateBookingHoldInput{
				BookingSearch: search, Guest: booking.BookingGuest{Name: "Aisyah", Email: "guest@example.test", Nationality: "MY"},
				UnitTypeID: kind.ID, RatePlanID: plan.ID, Version: quote.Digest, Token: booking.BookingHoldToken(ctx, ""),
				IP: fmt.Sprintf("192.0.2.%d", i+1),
			})
			results <- err
		}()
	}
	close(start)
	var winners, rejected int
	for range 2 {
		switch err := <-results; {
		case err == nil:
			winners++
		case errors.Is(err, inventory.ErrNoAvailability):
			rejected++
		default:
			t.Fatal(err)
		}
	}
	if winners != 1 || rejected != 1 {
		t.Fatalf("last unit had %d winners and %d refusals", winners, rejected)
	}
}

func bookingRaceDatabase(t *testing.T, ctx context.Context) context.Context {
	t.Helper()
	dsn, err := url.Parse(config.From(ctx).Database.URL)
	if err != nil {
		t.Fatal("invalid isolated database configuration")
	}
	admin, err := db.Open(db.Config{URL: dsn.String()}, postgres.Driver)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = admin.Close() })
	schema := fmt.Sprintf("booking_race_%d", time.Now().UnixNano())
	adminCtx := admin.Context(context.WithoutCancel(ctx))
	if _, err := db.Exec(adminCtx, "create schema "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := db.Exec(adminCtx, "drop schema "+schema+" cascade"); err != nil {
			t.Error(err)
		}
	})
	for _, table := range []string{
		"properties", "property_settings", "unit_types", "units", "beds", "stays", "stay_nights",
		"unit_blocks", "booking_website_settings", "booking_holds", "booking_hold_units", "booking_cancellation_policies", "booking_cancellation_steps", "rate_plans", "rate_plan_unit_types",
		"daily_rates", "rate_occupancy_prices", "rate_plan_stay_discounts", "rate_plan_inclusions", "rate_plan_arrival_weekdays", "taxes", "transaction_codes", "tax_transaction_codes", "activity_logs",
	} {
		if _, err := db.Exec(adminCtx, "create table "+schema+"."+table+" (like public."+table+" including all)"); err != nil {
			t.Fatal(err)
		}
	}
	query := dsn.Query()
	query.Set("search_path", schema)
	dsn.RawQuery = query.Encode()
	connection, err := db.Open(db.Config{URL: dsn.String()}, postgres.Driver)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = connection.Close() })
	scoped := connection.Context(ctx)
	if _, err := db.Unprepared(scoped, `
		create view booking_held_inventory as
		select id, property_id, unit_id, unit_type_id, arrival_date, departure_date, status, expires_at from booking_holds
		union all
		select h.id, h.property_id, u.unit_id, u.unit_type_id, h.arrival_date, h.departure_date, h.status, h.expires_at
		from booking_hold_units u join booking_holds h on h.id = u.booking_hold_id and h.property_id = u.property_id
	`); err != nil {
		t.Fatal(err)
	}
	return scoped
}

func bookingRaceInventory(t *testing.T, ctx context.Context) (models.Property, models.UnitType, models.RatePlan) {
	t.Helper()
	business, _ := date.Parse("2026-10-12")
	prop := models.Property{Code: "RM9999", Name: "Race property", Status: models.PropertyLive, Currency: "MYR", BusinessDate: business}
	if err := model.Create(ctx, &prop); err != nil {
		t.Fatal(err)
	}
	kind := models.UnitType{PropertyID: prop.ID, Name: "Studio", MaxAdults: 2, BaseOccupancy: 2}
	if err := model.Create(ctx, &kind); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(ctx, &models.Unit{PropertyID: prop.ID, UnitTypeID: kind.ID, Name: "Last studio", Status: models.UnitAvailable}); err != nil {
		t.Fatal(err)
	}
	plan := models.RatePlan{PropertyID: prop.ID, UnitTypeID: kind.ID, Name: "Online rate",
		NightlyRate: numeric.MustParse("100.00"), Active: true, BookableOnline: true}
	if err := model.Create(ctx, &plan); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "insert into rate_plan_unit_types (rate_plan_id, unit_type_id, created_at, updated_at) values (?, ?, now(), now())", plan.ID, kind.ID); err != nil {
		t.Fatal(err)
	}
	return prop, kind, plan
}
