package channels

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services"
)

type CertificationCheckItem struct {
	Key    string `json:"key"`
	Title  string `json:"title"`
	Area   string `json:"area"`
	Passed bool   `json:"passed"`
	Detail string `json:"detail"`
	TaskID string `json:"taskId,omitempty"`
}

func BuildChannelCertificationChecklist(ctx context.Context, prop *models.Property) ([]CertificationCheckItem, error) {
	cp, err := GetOrCreateChannelProperty(ctx, prop)
	if err != nil {
		return nil, err
	}
	utCount, _ := model.Query[models.ChannelUnitTypeMapping]().WhereEq("channel_property_id", cp.ID).Count(ctx)
	rpCount, _ := model.Query[models.ChannelRatePlanMapping]().WhereEq("channel_property_id", cp.ID).Count(ctx)

	availTask := latestARITaskID(ctx, cp.ID, "'availability'")
	restTask := latestARITaskID(ctx, cp.ID, "'rates', 'restrictions'")

	airbnbConn, airbnbErr := model.Query[models.ChannelConnection]().
		WhereEq("channel_property_id", cp.ID).WhereEq("ota_code", "airbnb").First(ctx)
	airbnbReady := airbnbErr == nil && airbnbConn.Status == models.ChannelConnActive && airbnbConn.AirbnbListingID != nil

	return []CertificationCheckItem{
		certItem("credentials", "Channex API keys and webhook secret configured", "Setup", services.From(ctx).ChannexConfigured(),
			"Read from environment variables only (CHANNEX_API_KEY, CHANNEX_GROUP_ID, CHANNEX_WEBHOOK_SECRET).", ""),
		certItem("structure", "Property, unit types, and rate plans synced", "Structure", cp.StructureSyncedAt != nil && utCount > 0 && rpCount > 0,
			"Synced through SyncChannelStructure with explicit Channex UUID mappings.", ""),
		certItem("full_sync", "500-day full sync completed in 2 batched calls", "ARI", cp.FullSyncedAt != nil,
			"1 x POST /availability and 1 x POST /restrictions covering 500 days.", ""),
		certItem("ari_availability", "Availability change pushed via outbox", "ARI", availTask != "",
			"Triggered automatically on booking, block, or unit inventory change.", availTask),
		certItem("ari_restrictions", "Rate and restriction change pushed via outbox", "ARI", restTask != "",
			"Coalesced per property and date span; rate 0 sent as stop_sell.", restTask),
		certItem("booking_new", "New OTA booking ingested and acknowledged", "Bookings", hasAckedRevisionKind(ctx, cp.ID, models.RevisionNew),
			"Verified HMAC webhook, idempotent on revision_id, acked only after save.", ""),
		certItem("booking_modified", "Modified OTA booking updates stay and acknowledges", "Bookings", hasAckedRevisionKind(ctx, cp.ID, models.RevisionModified),
			"Updates dates/guests and reprices posted nights via reversals.", ""),
		certItem("booking_cancelled", "Cancelled OTA booking frees inventory and acknowledges", "Bookings", hasAckedRevisionKind(ctx, cp.ID, models.RevisionCancelled),
			"Marks stay cancelled without mutating posted folio lines.", ""),
		certItem("airbnb_ready", "Airbnb channel connected, mapped, and live", "Airbnb", airbnbReady,
			"Airbnb listing linked through Channex with no extranet password stored.", ""),
	}, nil
}

func certItem(key, title, area string, passed bool, detail, taskID string) CertificationCheckItem {
	return CertificationCheckItem{Key: key, Title: title, Area: area, Passed: passed, Detail: detail, TaskID: taskID}
}

func latestARITaskID(ctx context.Context, cpID int64, kindsSQL string) string {
	id, _ := db.SelectOne[string](ctx, `
		select coalesce(task_id, '') from channel_ari_changes
		where channel_property_id = ? and kind in (`+kindsSQL+`) and sent_at is not null
		order by sent_at desc limit 1
	`, cpID)
	return id
}

func hasAckedRevisionKind(ctx context.Context, cpID int64, kind models.ChannelRevisionKind) bool {
	ok, _ := db.SelectOne[bool](ctx, `
		select exists(
			select 1 from channel_booking_revisions
			where channel_property_id = ? and kind = ? and acknowledged_at is not null
		)
	`, cpID, string(kind))
	return ok
}
