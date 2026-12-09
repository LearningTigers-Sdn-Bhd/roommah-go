package aiassistant_test

import (
	"context"
	"fmt"
	"math"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/model"

	"app/actions/aiassistant"
	"app/actions/core"
	"app/models"
	"app/tests"
)

func TestConcurrentTurnsWarnOnceAtLargeCap(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 10, 15, 6, 0, 0, 0, time.UTC))
	ctx := aiWarningRaceDatabase(t, client.Context())
	prop, owner, thread := seedWarningRace(t, ctx)
	turn := aiassistant.RecordTurnInput{Thread: thread, Model: "gpt-6-luna", InputTokens: 10_000}
	if _, err := aiassistant.RecordTurn(ctx, turn); err != nil {
		t.Fatal(err)
	}
	assertWarningCount(t, ctx, prop.ID, owner.ID, 0)

	start := make(chan struct{})
	results := make(chan error, 3)
	for range 3 {
		go func() {
			<-start
			_, err := aiassistant.RecordTurn(ctx, turn)
			results <- err
		}()
	}
	close(start)
	for range 3 {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	assertWarningCount(t, ctx, prop.ID, owner.ID, 1)
}

func assertWarningCount(t *testing.T, ctx context.Context, propertyID, ownerID, want int64) {
	t.Helper()
	count, err := db.SelectOne[int64](ctx, `
		select count(*) from staff_notifications where property_id = ? and user_id = ? and notification_type = ?
	`, propertyID, ownerID, models.NotifAICapNearlyReached)
	if err != nil || count != want {
		t.Fatalf("expected %d committed warnings, got %d (%v)", want, count, err)
	}
}

func seedWarningRace(t *testing.T, ctx context.Context) (models.Property, models.User, models.AIThread) {
	t.Helper()
	businessDate, _ := date.Parse("2026-10-15")
	prop := models.Property{Code: "RM9999", Name: "Cap race property", Currency: "MYR", BusinessDate: businessDate}
	owner := models.User{Name: "Cap race owner", Email: "cap-owner@example.test"}
	createRaceRow(t, ctx, &prop)
	createRaceRow(t, ctx, &owner)
	role := models.Role{PropertyID: prop.ID, Name: "Owner", DefaultRole: new(models.RoleOwner)}
	createRaceRow(t, ctx, &role)
	createRaceRow(t, ctx, &models.PropertyMembership{PropertyID: prop.ID, UserID: owner.ID, RoleID: role.ID})
	if err := core.SaveNotificationPreferences(ctx, &prop, &owner, []core.PreferenceInput{
		{Type: models.NotifAICapNearlyReached, InAppEnabled: true, MailEnabled: false},
	}); err != nil {
		t.Fatal(err)
	}

	const capMicros int64 = math.MaxInt64/80 + 1
	if _, err := aiassistant.SetMonthlyCap(ctx, &owner, &prop, new(capMicros)); err != nil {
		t.Fatal(err)
	}
	thread := models.AIThread{PropertyID: prop.ID, Place: models.AIPlaceConciergeLobby}
	createRaceRow(t, ctx, &thread)
	createRaceRow(t, ctx, &models.AITurn{
		PropertyID: prop.ID, AIThreadID: thread.ID, Model: "gpt-6-luna",
		CostMicros: capMicros - capMicros/5 - 3_000, Outcome: models.AIOutcomeAnswered,
		CreatedAt: date.Now(ctx),
	})
	return prop, owner, thread
}

func createRaceRow[T any](t *testing.T, ctx context.Context, row *T) {
	t.Helper()
	if err := model.Create(ctx, row); err != nil {
		t.Fatal(err)
	}
}

func aiWarningRaceDatabase(t *testing.T, ctx context.Context) context.Context {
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
	schema := fmt.Sprintf("ai_cap_race_%d", time.Now().UnixNano())
	adminCtx := admin.Context(context.WithoutCancel(ctx))
	if _, err := db.Exec(adminCtx, "create schema "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := db.Exec(adminCtx, "drop schema "+schema+" cascade"); err != nil {
			t.Error(err)
		}
	})
	for _, table := range []string{"properties", "property_settings", "users", "roles", "property_memberships",
		"role_permissions", "staff_notifications", "notification_preferences", "activity_logs", "ai_threads", "ai_turns"} {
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
	return connection.Context(ctx)
}
