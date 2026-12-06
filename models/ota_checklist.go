package models

import "time"

type OTAChecklistStatus string

const (
	OTARequested     OTAChecklistStatus = "requested"
	OTAHostConnected OTAChecklistStatus = "host_connected"
	OTAVerified      OTAChecklistStatus = "verified"
)

type OTAChecklistItem struct {
	ChannelCode      string             `json:"channel_code"`
	ConnectionStatus OTAChecklistStatus `json:"status"`
	ConnectionNotes  *string            `json:"notes"`
	ProcessedAt      *time.Time         `json:"processed_at"`
}
