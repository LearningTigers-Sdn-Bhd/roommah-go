package channels

import (
	"context"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/actions/core"
	"app/models"
)

var ErrOTAConnectionStatus = errors.New("mark the OTA connected in Channex before verifying it")
var ErrOTAAlreadyVerified = errors.New("this OTA has already been verified")

func OTAChecklist(ctx context.Context, propertyID int64) ([]models.OTAChecklistItem, error) {
	return db.Select[models.OTAChecklistItem](ctx, `
		select channel_code,connection_status,connection_notes,processed_at
		from property_onboarding_channels where property_id=? and selected order by channel_code
	`, propertyID)
}

func UpdateOTAChecklist(ctx context.Context, prop *models.Property, actor *models.User, code string, status models.OTAChecklistStatus, notes *string) error {
	if _, ok := models.LookupChannelOTA(code); !ok {
		return &db.NotFoundError{Table: "property_onboarding_channels"}
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		_, err := db.SelectOne[string](ctx, `
			insert into property_onboarding_channels(property_id,channel_code,selected,connection_status,connection_notes)
			values(?,?,true,?,?)
			on conflict(property_id,channel_code) do update
			set selected=true,connection_status=excluded.connection_status,connection_notes=excluded.connection_notes
			where property_onboarding_channels.connection_status<>'verified'
			returning channel_code
		`, prop.ID, code, status, core.TrimOptional(notes))
		if db.IsNotFound(err) {
			return ErrOTAAlreadyVerified
		}
		if err != nil {
			return err
		}
		return core.LogActivity(ctx, &prop.ID, actor, "ota-checklist.updated", "property", prop.ID, map[string]any{"ota": code, "status": status})
	})
}

func VerifyOTAChecklist(ctx context.Context, prop *models.Property, admin *models.User, code string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		status, err := db.SelectOne[models.OTAChecklistStatus](ctx, `
			select connection_status from property_onboarding_channels
			where property_id=? and channel_code=? and selected for update
		`, prop.ID, code)
		if err != nil || status == models.OTAVerified {
			return err
		}
		if status != models.OTAHostConnected {
			return ErrOTAConnectionStatus
		}
		if _, err := db.Exec(ctx, `
			update property_onboarding_channels set connection_status='verified',processed_at=?,processed_by=?
			where property_id=? and channel_code=?
		`, date.Now(ctx), admin.ID, prop.ID, code); err != nil {
			return err
		}
		return core.LogActivity(ctx, &prop.ID, admin, "ota-checklist.verified", "property", prop.ID, map[string]any{"ota": code})
	})
}
