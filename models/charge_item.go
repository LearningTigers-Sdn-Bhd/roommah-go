package models

import (
	"time"

	"go.laravel.com/numeric"
)

type ChargingUnit string

const (
	ChargingPerItem       ChargingUnit = "per_item"
	ChargingPerNight      ChargingUnit = "per_night"
	ChargingPerStay       ChargingUnit = "per_stay"
	ChargingPerGuest      ChargingUnit = "per_guest"
	ChargingPerGuestNight ChargingUnit = "per_guest_night"
)

func IsValidChargingUnit(u ChargingUnit) bool {
	switch u {
	case ChargingPerItem, ChargingPerNight, ChargingPerStay, ChargingPerGuest, ChargingPerGuestNight:
		return true
	default:
		return false
	}
}

func ChargingUnitOptions() []EnumOption {
	return []EnumOption{
		{Value: string(ChargingPerItem), Label: "Per item"},
		{Value: string(ChargingPerStay), Label: "Per stay"},
		{Value: string(ChargingPerNight), Label: "Per night"},
		{Value: string(ChargingPerGuest), Label: "Per guest"},
		{Value: string(ChargingPerGuestNight), Label: "Per guest / night"},
	}
}

type ChargeItem struct {
	ID                int64            `json:"id"`
	PropertyID        int64            `json:"property_id"`
	TransactionCodeID int64            `json:"transaction_code_id"`
	Name              string           `json:"name"`
	Description       *string          `json:"description"`
	DefaultAmount     *numeric.Decimal `json:"default_amount"`
	ChargingUnit      ChargingUnit     `json:"charging_unit" db:",default"`
	AllowOverride     bool             `json:"allow_override"`
	AutoAdd           bool             `json:"auto_add"`
	AutoAddChannels   bool             `json:"auto_add_channels"`
	Position          int              `json:"position" db:",default"`
	Active            bool             `json:"active" db:",default"`
	CreatedAt         time.Time        `json:"created_at"`
	UpdatedAt         time.Time        `json:"updated_at"`

	TransactionCode *TransactionCode `json:"transaction_code,omitzero" model:"belongs_to"`
}
