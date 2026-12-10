package channels

import (
	"app/handlers/admin/adminproperties"
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/channels"
	"app/guards"
	"app/models"
	"app/services"
)

func Index(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	cp, err := channels.GetOrCreateChannelProperty(r, prop)
	if err != nil {
		return web.Fail(err)
	}

	connections, err := model.Query[models.ChannelConnection]().
		WhereEq("property_id", prop.ID).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	rpMappings, err := model.Query[models.ChannelRatePlanMapping]().
		WhereEq("property_id", prop.ID).WhereEq("channel_property_id", cp.ID).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	otaMappings, err := model.Query[models.ChannelOTAMapping]().
		WhereEq("property_id", prop.ID).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	revisions, err := model.Query[models.ChannelBookingRevision]().
		WhereEq("property_id", prop.ID).WhereEq("channel_property_id", cp.ID).OrderByDesc("id").Limit(20).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	alerts, err := model.Query[models.ChannelAlert]().
		WhereEq("property_id", prop.ID).WhereEq("channel_property_id", cp.ID).WhereNull("resolved_at").OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	pendingARI, err := model.Query[models.ChannelARIChange]().
		WhereEq("property_id", prop.ID).WhereEq("channel_property_id", cp.ID).WhereNull("sent_at").Count(r)
	if err != nil {
		return web.Fail(err)
	}

	base := Path(r)
	admin := guards.IsAdminPropertyScope(r)
	props := inertia.Props{
		"channexConfigured": services.From(r).ChannexConfigured(),
		"canManage":         admin || guards.HasPermission(r, models.PermChannelsManage),
		"channelProperty": map[string]any{
			"id":                 cp.ID,
			"externalPropertyId": cp.ExternalPropertyID,
			"status":             cp.Status.Badge(),
			"pausedUntil":        cp.PausedUntil,
			"structureSyncedAt":  cp.StructureSyncedAt,
			"changesSentAt":      cp.ChangesSentAt,
			"fullSyncedAt":       cp.FullSyncedAt,
			"lastError":          cp.LastError,
			"pendingAriCount":    pendingARI,
		},
		"connections":      formatConnections(base, connections),
		"ratePlanMappings": rpMappings,
		"otaMappings":      otaMappings,
		"revisions":        formatRevisions(base, prop.Code, revisions),
		"alerts":           formatAlerts(base, alerts),
		"otaOptions":       models.SupportedChannelOTAs(),
		"structureSyncUrl": base + "/structure-sync",
		"fullSyncUrl":      base + "/full-sync",
		"connectUrl":       base + "/connections",
	}
	if admin {
		return renderAdminChannels(r, prop, cp.ID, props)
	}
	props["certificationUrl"] = base + "/certification"
	return inertia.Render("Settings/Channels", props)
}

func renderAdminChannels(r *web.Request, prop *models.Property, channelPropertyID int64, props inertia.Props) *web.Response {
	mappings, err := channexRoomMappings(r, prop.ID, channelPropertyID)
	if err != nil {
		return web.Fail(err)
	}
	shell, err := adminproperties.BuildShell(r, prop)
	if err != nil {
		return web.Fail(err)
	}
	props["adminCode"], props["propertyName"], props["roomMappings"], props["shell"] = prop.Code, prop.Name, mappings, shell
	return inertia.Render("Settings/Channels", props)
}

func formatConnections(base string, rows []models.ChannelConnection) []map[string]any {
	out := make([]map[string]any, len(rows))
	for i, c := range rows {
		out[i] = map[string]any{
			"id":                c.ID,
			"otaCode":           c.OTACode,
			"otaName":           c.OTAName,
			"channexCode":       c.ChannexCode,
			"externalChannelId": c.ExternalChannelID,
			"externalHotelId":   c.ExternalHotelID,
			"airbnbListingId":   c.AirbnbListingID,
			"status":            c.Status.Badge(),
			"isActive":          c.Status == models.ChannelConnActive,
			"activatedAt":       c.ActivatedAt,
			"mappingsUrl":       fmt.Sprintf("%s/connections/%d/mappings", base, c.ID),
			"activationUrl":     fmt.Sprintf("%s/connections/%d/activation", base, c.ID),
		}
	}
	return out
}

func formatRevisions(base, propCode string, rows []models.ChannelBookingRevision) []map[string]any {
	out := make([]map[string]any, len(rows))
	for i, rv := range rows {
		var stayURL string
		if rv.StayID != nil {
			stayURL = fmt.Sprintf("/p/%s/stays/%d", propCode, *rv.StayID)
		}
		out[i] = map[string]any{
			"id":                rv.ID,
			"externalBookingId": rv.ExternalBookingID,
			"revisionId":        rv.RevisionID,
			"kind":              rv.Kind.Label(),
			"processedAt":       rv.ProcessedAt,
			"acknowledgedAt":    rv.AcknowledgedAt,
			"stayId":            rv.StayID,
			"stayUrl":           stayURL,
			"error":             rv.Error,
			"retryUrl":          fmt.Sprintf("%s/revisions/%d/retry", base, rv.ID),
		}
	}
	return out
}

func formatAlerts(base string, rows []models.ChannelAlert) []map[string]any {
	out := make([]map[string]any, len(rows))
	for i, a := range rows {
		out[i] = map[string]any{
			"id":                a.ID,
			"event":             a.Event,
			"label":             a.Event.Label(),
			"externalBookingId": a.ExternalBookingID,
			"revisionId":        a.RevisionID,
			"createdAt":         a.CreatedAt,
			"resolveUrl":        fmt.Sprintf("%s/alerts/%d/resolve", base, a.ID),
		}
	}
	return out
}
