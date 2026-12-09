package models

import "time"

type KeyportDevice struct {
	ID                int64      `json:"id"`
	PublicID          string     `json:"public_id"`
	PropertyID        int64      `json:"property_id"`
	APITokenID        int64      `json:"-" db:"api_token_id"`
	Name              string     `json:"name"`
	Platform          *string    `json:"platform"`
	AgentVersion      *string    `json:"agent_version"`
	Simulator         bool       `json:"simulator" db:",default"`
	ClientCodePresent bool       `json:"client_code_present" db:",default"`
	LastSeenAt        *time.Time `json:"last_seen_at"`
	RevokedAt         *time.Time `json:"revoked_at"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`

	Property *Property             `json:"-" model:"belongs_to"`
	Readers  []KeyportDeviceReader `json:"readers,omitzero" model:"has_many"`
}

func (d KeyportDevice) Status(now time.Time) KeyportDeviceStatus {
	if d.RevokedAt != nil {
		return KeyportDeviceRevoked
	}
	if d.LastSeenAt != nil && now.Sub(*d.LastSeenAt) <= 60*time.Second {
		return KeyportDeviceOnline
	}
	return KeyportDeviceOffline
}

type KeyportDeviceReader struct {
	ID              int64  `json:"id"`
	KeyportDeviceID int64  `json:"keyport_device_id"`
	PropertyID      int64  `json:"property_id"`
	Kind            string `json:"kind"`
	State           string `json:"state"`
}
