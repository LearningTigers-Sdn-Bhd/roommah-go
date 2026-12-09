package models

import "time"

type PasscodeMode string

const (
	PasscodeModeGenerated PasscodeMode = "generated"
	PasscodeModeCustom    PasscodeMode = "custom"
)

func PasscodeModeOptions() []EnumOption {
	return []EnumOption{
		{Value: string(PasscodeModeGenerated), Label: "Lock-generated (no gateway needed)"},
		{Value: string(PasscodeModeCustom), Label: "Random PIN via gateway"},
	}
}

type PasscodeIssueTiming string

const (
	PasscodeTimingCheckIn    PasscodeIssueTiming = "at_check_in"
	PasscodeTimingPreArrival PasscodeIssueTiming = "pre_arrival"
)

func PasscodeTimingOptions() []EnumOption {
	return []EnumOption{
		{Value: string(PasscodeTimingCheckIn), Label: "At check-in"},
		{Value: string(PasscodeTimingPreArrival), Label: "Pre-arrival (timed from check-in)"},
	}
}

type PasscodeKind string

const (
	PasscodeKindGenerated PasscodeKind = "generated"
	PasscodeKindCustom    PasscodeKind = "custom"
)

type PasscodeStatus string

const (
	PasscodePending PasscodeStatus = "pending"
	PasscodeActive  PasscodeStatus = "active"
	PasscodeFailed  PasscodeStatus = "failed"
	PasscodeRevoked PasscodeStatus = "revoked"
	PasscodeExpired PasscodeStatus = "expired"
)

func (s PasscodeStatus) Label() string {
	switch s {
	case PasscodePending:
		return "Preparing"
	case PasscodeActive:
		return "Active"
	case PasscodeFailed:
		return "Failed"
	case PasscodeRevoked:
		return "Revoked"
	case PasscodeExpired:
		return "Expired"
	default:
		return string(s)
	}
}

func (s PasscodeStatus) Badge() Badge {
	tone := ToneNeutral
	switch s {
	case PasscodePending:
		tone = ToneInfo
	case PasscodeActive:
		tone = ToneSuccess
	case PasscodeFailed:
		tone = ToneDanger
	case PasscodeRevoked:
		tone = ToneWarning
	}
	return Badge{Value: string(s), Label: s.Label(), Tone: tone}
}

type DoorLockConnection struct {
	ID                    int64               `json:"id"`
	PropertyID            int64               `json:"property_id"`
	TTLockUsername        string              `json:"ttlock_username" db:"ttlock_username"`
	AccessTokenEncrypted  string              `json:"-"`
	RefreshTokenEncrypted string              `json:"-"`
	TokenExpiresAt        time.Time           `json:"token_expires_at"`
	Enabled               bool                `json:"enabled" db:",default"`
	PasscodeMode          PasscodeMode        `json:"passcode_mode" db:",default"`
	PasscodeLength        int                 `json:"passcode_length" db:",default"`
	IssueTiming           PasscodeIssueTiming `json:"issue_timing" db:",default"`
	LastTestedAt          *time.Time          `json:"last_tested_at"`
	LastError             *string             `json:"last_error"`
	CreatedAt             time.Time           `json:"created_at"`
	UpdatedAt             time.Time           `json:"updated_at"`
}

type DoorLock struct {
	ID             int64        `json:"id"`
	PropertyID     int64        `json:"property_id"`
	UnitID         *int64       `json:"unit_id"`
	Provider       LockProvider `json:"provider" db:",default"`
	TTLockLockID   *int64       `json:"ttlock_lock_id" db:"ttlock_lock_id"`
	LockNo         *string      `json:"lock_no" db:"lock_no"`
	Name           string       `json:"name"`
	BatteryPercent *int         `json:"battery_percent"`
	HasGateway     bool         `json:"has_gateway" db:",default"`
	SyncedAt       *time.Time   `json:"synced_at"`
	CreatedAt      time.Time    `json:"created_at"`
	UpdatedAt      time.Time    `json:"updated_at"`

	Unit *Unit `json:"unit,omitzero" model:"belongs_to"`
}

func (l DoorLock) IsTTLock() bool {
	return l.Provider == "" || l.Provider == LockProviderTTLock
}

func (l DoorLock) IsELock() bool {
	return l.Provider == LockProviderELock
}

type DoorPasscode struct {
	ID                  int64          `json:"id"`
	PropertyID          int64          `json:"property_id"`
	DoorLockID          int64          `json:"door_lock_id"`
	StayID              *int64         `json:"stay_id"`
	Kind                PasscodeKind   `json:"kind"`
	Status              PasscodeStatus `json:"status" db:",default"`
	CodeEncrypted       *string        `json:"-"`
	TTLockPasscodeID    *int64         `json:"ttlock_passcode_id" db:"ttlock_passcode_id"`
	Label               string         `json:"label"`
	StartsAt            time.Time      `json:"starts_at"`
	EndsAt              time.Time      `json:"ends_at"`
	Error               *string        `json:"error"`
	RevokeNoteEncrypted *string        `json:"-"`
	IssuedBy            *int64         `json:"issued_by"`
	RevokedAt           *time.Time     `json:"revoked_at"`
	IdempotencyKey      string         `json:"idempotency_key"`
	CreatedAt           time.Time      `json:"created_at"`
	UpdatedAt           time.Time      `json:"updated_at"`

	DoorLock *DoorLock `json:"door_lock,omitzero" model:"belongs_to"`
	Stay     *Stay     `json:"stay,omitzero" model:"belongs_to"`
}
