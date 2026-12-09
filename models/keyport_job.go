package models

import "time"

type KeyportJob struct {
	ID                 int64            `json:"id"`
	PublicID           string           `json:"public_id"`
	PropertyID         int64            `json:"property_id"`
	DoorLockID         *int64           `json:"door_lock_id"`
	StayID             *int64           `json:"stay_id"`
	DeviceID           *int64           `json:"device_id"`
	IssuedBy           *int64           `json:"issued_by"`
	Type               KeyportJobType   `json:"type"`
	Status             KeyportJobStatus `json:"status" db:",default"`
	DisplayRoom        string           `json:"display_room"`
	DisplayGuest       string           `json:"display_guest"`
	LockNo             string           `json:"lock_no"`
	CheckInLocal       string           `json:"check_in_local"`
	CheckOutLocal      *string          `json:"check_out_local"`
	Flags              int              `json:"flags" db:",default"`
	ExpectedSerial     *string          `json:"expected_serial"`
	Serial             *string          `json:"serial"`
	ErrorCode          *string          `json:"error_code"`
	ErrorMessage       *string          `json:"error_message"`
	ResultCardLockNo   *string          `json:"result_card_lock_no"`
	ResultCardCheckOut *string          `json:"result_card_check_out"`
	ResultCardFlags    *int             `json:"result_card_flags"`
	IdempotencyKey     string           `json:"idempotency_key"`
	ExpiresAt          time.Time        `json:"expires_at"`
	ClaimedAt          *time.Time       `json:"claimed_at"`
	LeaseUntil         *time.Time       `json:"lease_until"`
	FinishedAt         *time.Time       `json:"finished_at"`
	CreatedAt          time.Time        `json:"created_at"`
	UpdatedAt          time.Time        `json:"updated_at"`

	DoorLock *DoorLock      `json:"door_lock,omitzero" model:"belongs_to"`
	Stay     *Stay          `json:"stay,omitzero" model:"belongs_to"`
	Device   *KeyportDevice `json:"device,omitzero" model:"belongs_to"`
}
