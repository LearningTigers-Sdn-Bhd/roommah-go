package models

import "time"

type MediaDisk string

const (
	MediaDiskLocal MediaDisk = "local"
	MediaDiskR2    MediaDisk = "r2"
)

func (d MediaDisk) Label() string {
	switch d {
	case MediaDiskLocal:
		return "This server"
	case MediaDiskR2:
		return "Cloudflare R2"
	default:
		return string(d)
	}
}

func MediaDiskOptions() []EnumOption {
	return []EnumOption{
		{Value: string(MediaDiskLocal), Label: MediaDiskLocal.Label()},
		{Value: string(MediaDiskR2), Label: MediaDiskR2.Label()},
	}
}

type PlatformSetting struct {
	ID                      int64        `json:"id"`
	RequireGoLiveApproval   bool         `json:"require_go_live_approval" db:",default"`
	MediaDisk               MediaDisk    `json:"media_disk" db:",default"`
	AIBookingWebsiteEnabled bool         `json:"ai_booking_website_enabled" db:",default"`
	AIStaffHelperEnabled    bool         `json:"ai_staff_helper_enabled" db:",default"`
	DefaultDormStrategy     DormStrategy `json:"default_dorm_strategy" db:",default"`
	CreatedAt               time.Time    `json:"created_at"`
	UpdatedAt               time.Time    `json:"updated_at"`
}
