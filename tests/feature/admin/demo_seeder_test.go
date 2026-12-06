package admin_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"

	"app/models"
	"app/tests"
)

func TestDemoSeederBuildsGroupAndHistoryThroughActions(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "demo", "DEMO_PASSWORD": "DemoTestPass70"}))
	mailtest.New(client)
	client.TravelTo(time.Date(2026, 12, 2, 8, 0, 0, 0, time.UTC))
	client.Seed("demo")
	client.AssertDatabaseCount("properties", 2)
	client.AssertDatabaseCount("property_groups", 1)
	client.AssertDatabaseCount("units", 13)
	client.AssertDatabaseCount("unit_ownership_shares", 4)
	client.AssertDatabaseCount("owner_statements", 2)
	client.AssertDatabaseCount("guest_requests", 2)
	client.AssertDatabaseHas("stays", db.Values{"free_stay_kind": models.StayOwnerUse, "status": models.StayCheckedOut})
	client.AssertDatabaseHas("stays", db.Values{"external_reference": "DEMO-AB-1001", "status": models.StayCheckedOut})
	client.AssertDatabaseHas("stays", db.Values{"external_reference": "DEMO-BC-2001", "status": models.StayConfirmed})
	client.AssertDatabaseHas("payments", db.Values{"amount": "185.00"})
	client.AssertDatabaseHas("daily_statistics", db.Values{"units_sold": 1})
	client.AssertDatabaseHas("cleaning_tasks", db.Values{"status": "pending"})
}
