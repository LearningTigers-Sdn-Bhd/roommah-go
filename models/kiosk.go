package models

import "time"

type KioskStatus string

const (
	KioskWaitingForPairing KioskStatus = "waiting_for_pairing"
	KioskPaired            KioskStatus = "paired"
	KioskCodeExpired       KioskStatus = "code_expired"
	KioskRevoked           KioskStatus = "revoked"
)

func (s KioskStatus) Label() string {
	switch s {
	case KioskWaitingForPairing:
		return "Waiting for pairing"
	case KioskPaired:
		return "Paired"
	case KioskCodeExpired:
		return "Code expired"
	case KioskRevoked:
		return "Revoked"
	default:
		return string(s)
	}
}

type Kiosk struct {
	ID               int64      `json:"id"`
	PropertyID       int64      `json:"-"`
	APITokenID       *int64     `json:"-"`
	Name             string     `json:"name"`
	DeviceName       *string    `json:"device_name"`
	PairingCodeHash  *string    `json:"-"`
	PairingExpiresAt *time.Time `json:"pairing_expires_at"`
	PairedAt         *time.Time `json:"paired_at"`
	LastUsedAt       *time.Time `json:"last_used_at"`
	RevokedAt        *time.Time `json:"revoked_at"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"-"`
	Property         *Property  `json:"-" model:"belongs_to"`
}

func (k Kiosk) StatusAt(now time.Time) KioskStatus {
	if k.RevokedAt != nil {
		return KioskRevoked
	}
	if k.PairedAt != nil {
		return KioskPaired
	}
	if k.PairingExpiresAt != nil && !now.Before(*k.PairingExpiresAt) {
		return KioskCodeExpired
	}
	return KioskWaitingForPairing
}
