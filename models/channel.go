package models

import "time"

type ChannelPropertyStatus string

const (
	ChannelPropertyNotSynced ChannelPropertyStatus = "not_synced"
	ChannelPropertySynced    ChannelPropertyStatus = "synced"
	ChannelPropertyPaused    ChannelPropertyStatus = "paused"
	ChannelPropertyError     ChannelPropertyStatus = "error"
)

func (s ChannelPropertyStatus) Label() string {
	switch s {
	case ChannelPropertyNotSynced:
		return "Not synced"
	case ChannelPropertySynced:
		return "Synced"
	case ChannelPropertyPaused:
		return "Paused"
	case ChannelPropertyError:
		return "Error"
	default:
		return string(s)
	}
}

func (s ChannelPropertyStatus) Badge() Badge {
	tone := ToneNeutral
	switch s {
	case ChannelPropertySynced:
		tone = ToneSuccess
	case ChannelPropertyPaused:
		tone = ToneWarning
	case ChannelPropertyError:
		tone = ToneDanger
	}
	return Badge{Value: string(s), Label: s.Label(), Tone: tone}
}

type ChannelConnectionStatus string

const (
	ChannelConnDraft  ChannelConnectionStatus = "draft"
	ChannelConnMapped ChannelConnectionStatus = "mapped"
	ChannelConnActive ChannelConnectionStatus = "active"
	ChannelConnPaused ChannelConnectionStatus = "paused"
	ChannelConnError  ChannelConnectionStatus = "error"
)

func (s ChannelConnectionStatus) Label() string {
	switch s {
	case ChannelConnDraft:
		return "Draft"
	case ChannelConnMapped:
		return "Mapped"
	case ChannelConnActive:
		return "Live"
	case ChannelConnPaused:
		return "Paused"
	case ChannelConnError:
		return "Error"
	default:
		return string(s)
	}
}

func (s ChannelConnectionStatus) Badge() Badge {
	tone := ToneInfo
	switch s {
	case ChannelConnActive:
		tone = ToneSuccess
	case ChannelConnPaused:
		tone = ToneWarning
	case ChannelConnError:
		tone = ToneDanger
	case ChannelConnDraft:
		tone = ToneNeutral
	}
	return Badge{Value: string(s), Label: s.Label(), Tone: tone}
}

type ChannelSellMode string

const (
	SellModePerRoom   ChannelSellMode = "per_room"
	SellModePerPerson ChannelSellMode = "per_person"
)

type ChannelOTAOption struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	ChannexCode string `json:"channexCode"`
}

func SupportedChannelOTAs() []ChannelOTAOption {
	return []ChannelOTAOption{
		{Code: "airbnb", Name: "Airbnb", ChannexCode: "AirBNB"},
		{Code: "booking_com", Name: "Booking.com", ChannexCode: "BookingCom"},
		{Code: "agoda", Name: "Agoda", ChannexCode: "Agoda"},
		{Code: "expedia", Name: "Expedia", ChannexCode: "Expedia"},
		{Code: "hostelworld", Name: "Hostelworld", ChannexCode: "Hostelworld"},
	}
}

func LookupChannelOTA(code string) (ChannelOTAOption, bool) {
	for _, opt := range SupportedChannelOTAs() {
		if opt.Code == code {
			return opt, true
		}
	}
	return ChannelOTAOption{}, false
}

type ChannelProperty struct {
	ID                 int64                 `json:"id"`
	PropertyID         int64                 `json:"property_id"`
	Provider           string                `json:"provider" db:",default"`
	ExternalPropertyID *string               `json:"external_property_id"`
	Status             ChannelPropertyStatus `json:"status" db:",default"`
	DormStrategy       *DormStrategy         `json:"dorm_strategy"`
	PausedUntil        *time.Time            `json:"paused_until"`
	StructureSyncedAt  *time.Time            `json:"structure_synced_at"`
	ChangesSentAt      *time.Time            `json:"changes_sent_at"`
	FullSyncedAt       *time.Time            `json:"full_synced_at"`
	LastError          *string               `json:"last_error"`
	CreatedAt          time.Time             `json:"created_at"`
	UpdatedAt          time.Time             `json:"updated_at"`
}

type ChannelConnection struct {
	ID                int64                   `json:"id"`
	PropertyID        int64                   `json:"property_id"`
	ChannelPropertyID int64                   `json:"channel_property_id"`
	OTACode           string                  `json:"ota_code"`
	OTAName           string                  `json:"ota_name"`
	ChannexCode       string                  `json:"channex_code"`
	ExternalChannelID *string                 `json:"external_channel_id"`
	ExternalHotelID   *string                 `json:"external_hotel_id"`
	AirbnbListingID   *string                 `json:"airbnb_listing_id"`
	Status            ChannelConnectionStatus `json:"status" db:",default"`
	ActivatedAt       *time.Time              `json:"activated_at"`
	LastError         *string                 `json:"last_error"`
	CreatedAt         time.Time               `json:"created_at"`
	UpdatedAt         time.Time               `json:"updated_at"`
}

type ChannelUnitTypeMapping struct {
	ID                 int64         `json:"id"`
	PropertyID         int64         `json:"property_id"`
	ChannelPropertyID  int64         `json:"channel_property_id"`
	UnitTypeID         int64         `json:"unit_type_id"`
	ExternalRoomTypeID string        `json:"external_room_type_id"`
	DormStrategy       *DormStrategy `json:"dorm_strategy"`
	CreatedAt          time.Time     `json:"created_at"`
	UpdatedAt          time.Time     `json:"updated_at"`
}

type ChannelRatePlanMapping struct {
	ID                 int64           `json:"id"`
	PropertyID         int64           `json:"property_id"`
	ChannelPropertyID  int64           `json:"channel_property_id"`
	RatePlanID         int64           `json:"rate_plan_id"`
	UnitTypeID         int64           `json:"unit_type_id"`
	ExternalRatePlanID string          `json:"external_rate_plan_id"`
	SellMode           ChannelSellMode `json:"sell_mode" db:",default"`
	CreatedAt          time.Time       `json:"created_at"`
	UpdatedAt          time.Time       `json:"updated_at"`
}

type ChannelOTAMapping struct {
	ID                       int64     `json:"id"`
	PropertyID               int64     `json:"property_id"`
	ChannelConnectionID      int64     `json:"channel_connection_id"`
	ChannelRatePlanMappingID int64     `json:"channel_rate_plan_mapping_id"`
	Occupancy                int       `json:"occupancy" db:",default"`
	OTARoomCode              string    `json:"ota_room_code"`
	OTARateCode              string    `json:"ota_rate_code"`
	IsPrimary                bool      `json:"is_primary" db:",default"`
	CreatedAt                time.Time `json:"created_at"`
	UpdatedAt                time.Time `json:"updated_at"`
}
