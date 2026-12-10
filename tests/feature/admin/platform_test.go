package admin_test

import (
	"errors"
	"net/url"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/actions/channels"
	"app/actions/platform"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestSignInLogFiltersByAccountAndPrunesOldRows(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	staff := client.Create(factories.User)

	client.Get("/admin/sign-in-log").AssertRedirect("/login")
	client.From("/login").WithHeader("User-Agent", "Mozilla/5.0 (Windows NT 10.0) Chrome/123.0").
		Post("/login", url.Values{"email": {admin.Email}, "password": {"wrong password"}}).AssertInvalid("email")
	client.Post("/login", url.Values{"email": {admin.Email}, "password": {"password"}}).AssertRedirect("/admin/sign-in-log")

	client.ActingAs(&staff).Get("/admin/sign-in-log").AssertNotFound()
	path := "/admin/sign-in-log?user=" + strconv.FormatInt(admin.ID, 10) + "&result=failed"
	client.ActingAs(&admin).Get(path).AssertOK().AssertInertia("Admin/SignIns").
		AssertProp("events.0.user_id", admin.ID).AssertProp("events.0.result", "failed").
		AssertProp("events.0.browser", "Chrome").AssertProp("events.0.os", "Windows").
		AssertPropMissing("events.0.encrypted_ip").AssertPropMissing("events.0.password")

	ctx := client.Context()
	_, err := db.Exec(ctx, "update sign_in_events set occurred_at=? where result='failed'", date.Now(ctx).Add(-91*24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if err := platform.PruneSignIns(ctx); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("sign_in_events", 1)
	client.AssertDatabaseHas("sign_in_events", db.Values{"user_id": admin.ID, "result": models.SignInSucceeded})
}

func TestPropertyDirectoryFiltersAndDashboardCounts(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	staff := client.Create(factories.User)
	property := client.Create(factories.Property, func(prop *models.Property) {
		prop.Name = "Semporna Bay"
		prop.City = new("Semporna")
		prop.Status = models.PropertyPendingApproval
	})
	client.Create(factories.Property, func(prop *models.Property) {
		prop.Name = "Semporna Hills"
		prop.Status = models.PropertyLive
	})

	client.ActingAs(&staff).Get("/admin").AssertNotFound()
	client.ActingAs(&admin).Get("/admin/properties?search=semporna&status=pending_approval").
		AssertOK().AssertInertia("Admin/Properties").AssertProp("properties.0.code", property.Code).
		AssertPropMissing("properties.1")
	page := client.ActingAs(&admin).Get("/admin").AssertOK().AssertInertia("Admin/Dashboard").AssertDeferred("todo", "summary")
	page.ReloadOnly("todo", "summary").AssertOK().AssertInertia("Admin/Dashboard").
		AssertProp("todo.0.count", 1).AssertProp("todo.0.label", "Waiting for approval").
		AssertProp("summary.statuses.1.count", 1)
}

func TestSuspensionBlocksDirectChannelUpdatesAndPreservesTenantIsolation(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	property := client.Create(factories.Property)
	unrelated := client.Create(factories.User)

	client.ActingAs(&admin).Post("/admin/properties/"+property.Code+"/suspensions", nil).AssertRedirect("/admin/properties/" + property.Code)
	if _, err := channels.SyncChannelStructure(client.Context(), &property, &admin); !errors.Is(err, channels.ErrChannelSuspended) {
		t.Fatalf("sync using a previously loaded property returned %v", err)
	}
	client.ActingAs(&unrelated).Get("/p/" + property.Code + "/stays").AssertNotFound()
	client.ActingAs(&admin).Delete("/admin/properties/" + property.Code + "/suspensions").AssertRedirect("/admin/properties/" + property.Code)
	client.AssertDatabaseHas("properties", db.Values{"id": property.ID, "status": property.Status})
}
