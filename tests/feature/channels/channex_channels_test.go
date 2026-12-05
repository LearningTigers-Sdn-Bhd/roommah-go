package channels_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/actions/access"
	"app/actions/channels"
	"app/database/factories"
	"app/features"
	"app/jobs"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func channexTestEnv() laraveltest.Option {
	return laraveltest.Env(map[string]string{
		"CHANNEX_BASE_URL":       "https://channex.fake.test/api/v1",
		"CHANNEX_API_KEY":        "channex_test_api_key",
		"CHANNEX_GROUP_ID":       "grp-test-1",
		"CHANNEX_WEBHOOK_SECRET": "channex_whsec_test",
	})
}

func seedChannelPropertyFixture(t *testing.T, client *laraveltest.Client) (models.Property, models.User, models.UnitType, models.Unit, models.RatePlan) {
	t.Helper()
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	ut := client.Create(factories.UnitType.For("property", prop))
	unit := client.Create(factories.Unit.For("property", prop).For("unit_type", ut))
	plan := client.Create(factories.RatePlan.For("property", prop).For("unit_type", ut))
	if err := feature.For(&prop).Activate(client.Context(), features.ChannelManager); err != nil {
		t.Fatal(err)
	}
	return prop, owner, ut, unit, plan
}

func TestChannelsFeatureGateMissingKeysPermissionsAndTenantIsolation(t *testing.T) {
	// Missing Channex keys: page still works with warning, buttons disabled, zero network calls.
	client := tests.New(t)
	httpclienttest.New(client).PreventStrayRequests()
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	base := "/p/" + prop.Code + "/settings/channels"

	// 1. Feature flag off -> 404.
	client.ActingAs(&owner).Get(base).AssertNotFound()
	client.ActingAs(&owner).Get(base + "/certification").AssertNotFound()
	client.ActingAs(&owner).Post(base+"/structure-sync", nil).AssertNotFound()

	// 2. Turn flag on -> missing keys renders warning and refuses outbound sync cleanly.
	if err := feature.For(&prop).Activate(client.Context(), features.ChannelManager); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&owner).Get(base).AssertOK().
		AssertInertia("Settings/Channels").
		AssertProp("channexConfigured", false)
	client.ActingAs(&owner).From(base).Post(base+"/structure-sync", nil).AssertInvalid("channex")

	// 3. Permissions: cleaner gets 403; viewer gets 200 on GET and 403 on POST/PUT/DELETE.
	cleaner := client.Create(factories.User)
	fixtures.AttachMembership(t, client, prop, cleaner, fixtures.SeedRoleByDefault(t, client, prop, models.RoleCleaning))
	client.ActingAs(&cleaner).Get(base).AssertForbidden()
	client.ActingAs(&cleaner).Get(base + "/certification").AssertForbidden()

	viewerRole, err := access.CreateCustomRole(client.Context(), &prop, &owner, true, "Channel Viewer", []models.Permission{models.PermChannelsView})
	if err != nil {
		t.Fatal(err)
	}
	viewer := client.Create(factories.User)
	fixtures.AttachMembership(t, client, prop, viewer, viewerRole)
	client.ActingAs(&viewer).Get(base).AssertOK()
	client.ActingAs(&viewer).Get(base + "/certification").AssertOK()
	client.ActingAs(&viewer).Post(base+"/structure-sync", nil).AssertForbidden()
	client.ActingAs(&viewer).Post(base+"/full-sync", nil).AssertForbidden()
	client.ActingAs(&viewer).Post(base+"/connections", nil).AssertForbidden()
	client.ActingAs(&viewer).Put(base+"/connections/1/mappings", nil).AssertForbidden()
	client.ActingAs(&viewer).Post(base+"/connections/1/activation", nil).AssertForbidden()
	client.ActingAs(&viewer).Delete(base + "/connections/1/activation").AssertForbidden()
	client.ActingAs(&viewer).Post(base+"/revisions/1/retry", nil).AssertForbidden()
	client.ActingAs(&viewer).Post(base+"/alerts/1/resolve", nil).AssertForbidden()

	// 4. Cross-property tenant isolation -> 404 for another property's connection/alert/revision IDs.
	otherProp := client.Create(factories.Property)
	if err := feature.For(&otherProp).Activate(client.Context(), features.ChannelManager); err != nil {
		t.Fatal(err)
	}
	otherCP, _ := channels.GetOrCreateChannelProperty(client.Context(), &otherProp)
	otherConn := models.ChannelConnection{
		PropertyID: otherProp.ID, ChannelPropertyID: otherCP.ID,
		OTACode: "airbnb", OTAName: "Airbnb", ChannexCode: "AirBNB", Status: models.ChannelConnDraft,
	}
	_ = model.Create(client.Context(), &otherConn)
	_ = channels.RecordChannelAlert(client.Context(), otherProp.ID, otherCP.ID, models.AlertSyncError, nil, nil, `{}`)
	otherAlert, _ := model.Query[models.ChannelAlert]().WhereEq("property_id", otherProp.ID).First(client.Context())
	otherRev := models.ChannelBookingRevision{
		PropertyID: otherProp.ID, ChannelPropertyID: otherCP.ID,
		ExternalBookingID: "ext-other", RevisionID: "rev-other-1", Kind: models.RevisionNew, Payload: `{}`,
	}
	_ = model.Create(client.Context(), &otherRev)

	client.ActingAs(&owner).Post(fmt.Sprintf("%s/alerts/%d/resolve", base, otherAlert.ID), nil).AssertNotFound()
	client.ActingAs(&owner).Post(fmt.Sprintf("%s/revisions/%d/retry", base, otherRev.ID), nil).AssertNotFound()
	client.ActingAs(&owner).PutJSON(fmt.Sprintf("%s/connections/%d/mappings", base, otherConn.ID), map[string]any{"mappings": []any{}}).AssertNotFound()
}

func TestChannexStructureSyncAirbnbConnectionMappingsAndCertification(t *testing.T) {
	client := tests.New(t, channexTestEnv())
	queued := queuetest.New(client)
	httpclienttest.New(client).PreventStrayRequests().
		Respond("channex.fake.test/api/v1/properties", httpclienttest.JSON(map[string]any{"data": map[string]any{"id": "chx-prop-1"}})).
		Respond("channex.fake.test/api/v1/room_types", httpclienttest.JSON(map[string]any{"data": map[string]any{"id": "chx-rt-1"}})).
		Respond("channex.fake.test/api/v1/rate_plans", httpclienttest.JSON(map[string]any{"data": map[string]any{"id": "chx-rp-1"}})).
		Respond("channex.fake.test/api/v1/channels/test_connection", httpclienttest.JSON(map[string]any{"data": map[string]any{"ok": true}})).
		Respond("channex.fake.test/api/v1/channels", httpclienttest.JSON(map[string]any{"data": map[string]any{"id": "chx-chan-airbnb"}})).
		Respond("channex.fake.test/api/v1/channels/chx-chan-airbnb", httpclienttest.JSON(map[string]any{"data": map[string]any{"id": "chx-chan-airbnb"}})).
		Respond("channex.fake.test/api/v1/channels/chx-chan-airbnb/activate", httpclienttest.JSON(map[string]any{"meta": map[string]any{"message": "ok"}})).
		Respond("channex.fake.test/api/v1/channels/chx-chan-airbnb/deactivate", httpclienttest.JSON(map[string]any{"meta": map[string]any{"message": "ok"}}))

	prop, owner, ut, _, plan := seedChannelPropertyFixture(t, client)
	base := "/p/" + prop.Code + "/settings/channels"

	// Queue structure sync via HTTP (runs in background job, never inside web request).
	client.ActingAs(&owner).Post(base+"/structure-sync", nil).AssertRedirect(base)
	queued.AssertPushed(func(j queuetest.Job[jobs.SyncChannelStructure]) bool { return j.Job.PropertyID == prop.ID })

	// Run structure sync job directly -> creates Channex property, room type, rate plan & queues 500-day full sync.
	cp, err := channels.SyncChannelStructure(client.Context(), &prop, &owner)
	if err != nil {
		t.Fatalf("sync structure: %v", err)
	}
	if cp.ExternalPropertyID == nil || *cp.ExternalPropertyID != "chx-prop-1" || cp.Status != models.ChannelPropertySynced {
		t.Fatalf("unexpected channel property: %+v", cp)
	}
	client.AssertDatabaseHas("channel_unit_type_mappings", db.Values{"unit_type_id": ut.ID, "external_room_type_id": "chx-rt-1"})
	client.AssertDatabaseHas("channel_rate_plan_mappings", db.Values{"rate_plan_id": plan.ID, "external_rate_plan_id": "chx-rp-1"})
	queued.AssertPushed(func(j queuetest.Job[jobs.FlushChannelARI]) bool { return j.Job.ChannelPropertyID == cp.ID })

	// Connect Airbnb channel with listing ID (no OTA password stored).
	client.ActingAs(&owner).Post(base+"/connections", url.Values{
		"ota_code":          {"airbnb"},
		"airbnb_listing_id": {"AIR-998877"},
	}).AssertRedirect(base)
	conn, err := model.Query[models.ChannelConnection]().WhereEq("property_id", prop.ID).WhereEq("ota_code", "airbnb").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if conn.AirbnbListingID == nil || *conn.AirbnbListingID != "AIR-998877" || conn.Status != models.ChannelConnDraft {
		t.Fatalf("unexpected airbnb connection: %+v", conn)
	}

	// Activating before mapping is refused.
	client.ActingAs(&owner).From(base).Post(fmt.Sprintf("%s/connections/%d/activation", base, conn.ID), nil).AssertInvalid("connection")

	// Save mapping and activate Airbnb.
	rpm, _ := model.Query[models.ChannelRatePlanMapping]().WhereEq("property_id", prop.ID).First(client.Context())
	client.ActingAs(&owner).PutJSON(fmt.Sprintf("%s/connections/%d/mappings", base, conn.ID), map[string]any{
		"mappings": []map[string]any{{
			"rate_plan_mapping_id": rpm.ID, "occupancy": 2,
			"ota_room_code": "AIR-998877", "ota_rate_code": "STD", "is_primary": true,
		}},
	}).AssertRedirect(base)
	client.ActingAs(&owner).Post(fmt.Sprintf("%s/connections/%d/activation", base, conn.ID), nil).AssertRedirect(base)
	client.AssertDatabaseHas("channel_connections", db.Values{"id": conn.ID, "status": "active"})

	// Certification checklist page reflects live state including Airbnb readiness.
	client.ActingAs(&owner).Get(base + "/certification").AssertOK().AssertInertia("Settings/ChannelCertification")

	// Pause connection works cleanly.
	client.ActingAs(&owner).Delete(fmt.Sprintf("%s/connections/%d/activation", base, conn.ID)).AssertRedirect(base)
	client.AssertDatabaseHas("channel_connections", db.Values{"id": conn.ID, "status": "paused"})
}
