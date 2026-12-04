package actions

import (
	"context"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var ErrInvalidMediaDisk = errors.New("unsupported media storage disk")

type UpdatePlatformSettingsInput struct {
	RequireGoLiveApproval   *bool
	MediaDisk               *models.MediaDisk
	AIBookingWebsiteEnabled *bool
	AIStaffHelperEnabled    *bool
}

func GetPlatformSettings(ctx context.Context) (models.PlatformSetting, error) {
	return model.Find[models.PlatformSetting](ctx, 1)
}

func UpdatePlatformSettings(ctx context.Context, actor *models.User, input UpdatePlatformSettingsInput) (models.PlatformSetting, bool, error) {
	var changed bool
	updated, err := db.TransactionValue(ctx, func(ctx context.Context) (models.PlatformSetting, error) {
		settings, err := db.SelectOne[models.PlatformSetting](ctx, "select * from platform_settings where id = 1 for update")
		if err != nil {
			return models.PlatformSetting{}, err
		}

		diff := map[string]any{}
		if input.RequireGoLiveApproval != nil && *input.RequireGoLiveApproval != settings.RequireGoLiveApproval {
			diff["require_go_live_approval"] = map[string]any{"old": settings.RequireGoLiveApproval, "new": *input.RequireGoLiveApproval}
			settings.RequireGoLiveApproval = *input.RequireGoLiveApproval
		}
		if input.MediaDisk != nil && *input.MediaDisk != settings.MediaDisk {
			if *input.MediaDisk != models.MediaDiskLocal && *input.MediaDisk != models.MediaDiskR2 {
				return models.PlatformSetting{}, ErrInvalidMediaDisk
			}
			diff["media_disk"] = map[string]any{"old": settings.MediaDisk, "new": *input.MediaDisk}
			settings.MediaDisk = *input.MediaDisk
		}
		if input.AIBookingWebsiteEnabled != nil && *input.AIBookingWebsiteEnabled != settings.AIBookingWebsiteEnabled {
			diff["ai_booking_website_enabled"] = map[string]any{"old": settings.AIBookingWebsiteEnabled, "new": *input.AIBookingWebsiteEnabled}
			settings.AIBookingWebsiteEnabled = *input.AIBookingWebsiteEnabled
		}
		if input.AIStaffHelperEnabled != nil && *input.AIStaffHelperEnabled != settings.AIStaffHelperEnabled {
			diff["ai_staff_helper_enabled"] = map[string]any{"old": settings.AIStaffHelperEnabled, "new": *input.AIStaffHelperEnabled}
			settings.AIStaffHelperEnabled = *input.AIStaffHelperEnabled
		}

		if len(diff) == 0 {
			return settings, nil
		}

		changed = true
		if err := model.Save(ctx, &settings); err != nil {
			return models.PlatformSetting{}, err
		}

		return settings, LogActivity(ctx, nil, actor, "platform_settings.updated", "platform_setting", settings.ID, diff)
	})

	return updated, changed, err
}
