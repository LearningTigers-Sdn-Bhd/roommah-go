package apiaccess_test

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/models"
)

func TestConcurrentAPIWriteRetriesCommitOneWrite(t *testing.T) {
	client := newAPIClient(t)
	connection := newAPIRaceConnection(t, client.Context())
	ctx := connection.Context(client.Context())
	businessDate, _ := date.Parse("2026-12-09")
	property := models.Property{Code: "RM9999", Name: "API test property", Currency: "MYR", BusinessDate: businessDate}
	if err := model.Create(ctx, &property); err != nil {
		t.Fatal(err)
	}
	token := issueToken(t, ctx, property.ID, models.APIAbilityAIChat)
	api := client.WithContext(connection.Context).WithToken(token).WithHeader("Idempotency-Key", "concurrent")
	path := "/api/token-probe/" + property.Code + "/write/create"
	start := make(chan struct{})
	responses := make(chan *webtest.Response, 2)
	for range 2 {
		go func() {
			<-start
			responses <- api.PostBody(path, "application/json", []byte(initialWrite))
		}()
	}
	close(start)
	var replays int
	for range 2 {
		response := <-responses
		if response.Status != http.StatusCreated {
			t.Fatalf("expected concurrent write to return 201, got %d: %s", response.Status, response.Body)
		}
		if response.Header.Get("Idempotent-Replayed") == "true" {
			replays++
		}
	}
	if replays != 1 {
		t.Fatalf("expected one replay, got %d", replays)
	}
	assertWriteCount(t, ctx, property.ID, 1)
}

func newAPIRaceConnection(t *testing.T, ctx context.Context) *db.DB {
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
	schema := fmt.Sprintf("api_race_%d", time.Now().UnixNano())
	adminCtx := admin.Context(context.WithoutCancel(ctx))
	execute(t, adminCtx, "create schema "+schema)
	t.Cleanup(func() { execute(t, adminCtx, "drop schema "+schema+" cascade") })
	for _, table := range []string{"properties", "activity_logs", "api_tokens", "api_idempotency_keys"} {
		execute(t, adminCtx, "create table "+schema+"."+table+" (like public."+table+" including all)")
	}
	query := dsn.Query()
	query.Set("search_path", schema)
	dsn.RawQuery = query.Encode()
	connection, err := db.Open(db.Config{URL: dsn.String()}, postgres.Driver)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = connection.Close() })
	return connection
}
