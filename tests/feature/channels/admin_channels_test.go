package channels_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestAdminChannelTabIsGatedAndScoped(t *testing.T) {
	client := tests.New(t, channexTestEnv(), laraveltest.Env(map[string]string{"SUPPORT_REQUIRE_2FA": "true"}))
	httpclienttest.New(client).PreventStrayRequests()
	queued := queuetest.New(client)
	admin := client.Create(factories.User.State(factories.Admin))
	off := client.Create(factories.Property)
	prop, owner, unit, _, plan := seedChannelPropertyFixture(t, client)
	base := "/admin/properties/" + prop.Code + "/channels"
	client.Get(base).AssertRedirect("/login")
	client.ActingAs(&owner).Get(base).AssertNotFound()
	client.ActingAs(&owner).Post(base+"/full-sync", nil).AssertNotFound()
	client.ActingAs(&admin).Get("/admin/properties/"+off.Code+"/features").AssertInertia("Admin/PropertyFeatures").
		AssertProp("channelsActive", false)
	client.ActingAs(&admin).Get("/admin/properties/" + off.Code + "/channels").AssertNotFound()
	client.ActingAs(&admin).Post("/admin/properties/"+off.Code+"/channels/full-sync", nil).AssertNotFound()
	client.ActingAs(&admin).Get("/admin/properties/UNKNOWN/channels").AssertNotFound()
	client.ActingAs(&admin).Get(base).AssertInertia("Settings/Channels").AssertProp("adminCode", prop.Code)
	client.ActingAs(&admin).PostJSON(base+"/full-sync", map[string]any{}).AssertForbidden()

	fixtures.EnableAndConfirmTwoFactor(t, client, &admin)
	client.ActingAs(&admin).From(base).Post(base+"/full-sync", nil).AssertInvalid("channex")
	cp := setupSyncedChannelProperty(t, client, prop, unit, plan)
	other, _, otherUnit, _, otherPlan := seedChannelPropertyFixture(t, client)
	otherCP := setupSyncedChannelProperty(t, client, other, otherUnit, otherPlan)
	ownRev := seedAdminChannelRevision(t, client, cp, "own")
	foreignRev := seedAdminChannelRevision(t, client, otherCP, "foreign")
	client.ActingAs(&admin).Get(base).AssertInertia("Settings/Channels").
		AssertProp("channelProperty.externalPropertyId", *cp.ExternalPropertyID).
		AssertProp("roomMappings.0.name", unit.Name).
		AssertProp("roomMappings.0.rates.0.externalId", "chx-rp-ari").
		AssertProp("revisions.0.externalBookingId", ownRev.ExternalBookingID).
		AssertPropMissing("revisions.1")
	client.ActingAs(&admin).Post(fmt.Sprintf("%s/revisions/%d/retry", base, foreignRev.ID), nil).AssertNotFound()
	client.ActingAs(&admin).Post(base+"/full-sync", nil).AssertRedirect(base)
	queued.AssertPushed(func(j queuetest.Job[jobs.FlushChannelARI]) bool { return j.Job.ChannelPropertyID == cp.ID })
	client.AssertDatabaseHas("activity_logs", db.Values{"property_id": prop.ID, "event": "channel.full_sync_queued"})
	cp.FullSyncedAt = new(date.Now(client.Context()))
	if err := model.Save(client.Context(), &cp); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).From(base).Post(base+"/full-sync", nil).AssertInvalid("channex")
}

func seedAdminChannelRevision(t *testing.T, client *laraveltest.Client, cp models.ChannelProperty, code string) models.ChannelBookingRevision {
	t.Helper()
	row := models.ChannelBookingRevision{
		PropertyID: cp.PropertyID, ChannelPropertyID: cp.ID, RevisionID: code, ExternalBookingID: code,
		Kind: models.RevisionNew, Payload: `{"private":"never expose"}`,
	}
	if err := model.Create(client.Context(), &row); err != nil {
		t.Fatal(err)
	}
	return row
}

func TestAdminConnectsMapsAndActivatesOTA(t *testing.T) {
	client := tests.New(t, channexTestEnv())
	response := httpclienttest.JSON(map[string]any{"data": map[string]any{"id": "chx-admin"}})
	httpclienttest.New(client).PreventStrayRequests().
		Respond("channex.fake.test/api/v1/channels/test_connection", response).
		Respond("channex.fake.test/api/v1/channels", response).
		Respond("channex.fake.test/api/v1/channels/chx-admin", response).
		Respond("channex.fake.test/api/v1/channels/chx-admin/activate", response)
	admin := client.Create(factories.User.State(factories.Admin))
	prop, _, unit, _, plan := seedChannelPropertyFixture(t, client)
	setupSyncedChannelProperty(t, client, prop, unit, plan)
	base := "/admin/properties/" + prop.Code + "/channels"
	client.ActingAs(&admin).Post(base+"/connections", url.Values{
		"ota_code": {"agoda"}, "external_hotel_id": {"1234567"},
	}).AssertRedirect(base)
	conn, err := model.Query[models.ChannelConnection]().WhereEq("property_id", prop.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	mapping, err := model.Query[models.ChannelRatePlanMapping]().WhereEq("property_id", prop.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("%s/connections/%d", base, conn.ID)
	other, _, _, _, _ := seedChannelPropertyFixture(t, client)
	client.ActingAs(&admin).PutJSON(fmt.Sprintf("/admin/properties/%s/channels/connections/%d/mappings", other.Code, conn.ID),
		map[string]any{"mappings": []any{}}).AssertNotFound()
	client.ActingAs(&admin).PutJSON(path+"/mappings", map[string]any{"mappings": []map[string]any{{
		"rate_plan_mapping_id": mapping.ID, "occupancy": 2, "ota_room_code": "5521", "ota_rate_code": "BAR", "is_primary": true,
	}}}).AssertRedirect(base)
	client.ActingAs(&admin).Post(path+"/activation", nil).AssertRedirect(base)
	client.AssertDatabaseHas("channel_ota_mappings", db.Values{"property_id": prop.ID, "ota_room_code": "5521", "occupancy": 2})
	client.AssertDatabaseHas("channel_connections", db.Values{"id": conn.ID, "status": models.ChannelConnActive})
}
