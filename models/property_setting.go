package models

import (
	"strings"
	"time"

	"go.laravel.com/numeric"
)

type Locale string

const (
	LocaleEnglish Locale = "en"
	LocaleMalay   Locale = "ms"
)

func AllLocales() []Locale {
	return []Locale{LocaleEnglish, LocaleMalay}
}

func (l Locale) Valid() bool {
	return l == LocaleEnglish || l == LocaleMalay
}

func (l Locale) Label() string {
	switch l {
	case LocaleEnglish:
		return "English"
	case LocaleMalay:
		return "Bahasa Malaysia"
	default:
		return string(l)
	}
}

func ParseLocale(raw string) (Locale, bool) {
	clean := strings.ToLower(strings.TrimSpace(raw))
	if clean == "" {
		return "", false
	}
	if i := strings.IndexAny(clean, "-_"); i > 0 {
		clean = clean[:i]
	}
	loc := Locale(clean)
	return loc, loc.Valid()
}

func ParseAcceptLanguage(header string) (Locale, bool) {
	for part := range strings.SplitSeq(header, ",") {
		tag, _, _ := strings.Cut(part, ";")
		if loc, ok := ParseLocale(tag); ok {
			return loc, true
		}
	}
	return "", false
}

type WeekendNights string

const (
	WeekendFriSat WeekendNights = "fri_sat"
	WeekendSatSun WeekendNights = "sat_sun"
)

func LocaleOptions() []EnumOption {
	return []EnumOption{
		{Value: string(LocaleEnglish), Label: "English"},
		{Value: string(LocaleMalay), Label: "Bahasa Malaysia"},
	}
}

func WeekendNightOptions() []EnumOption {
	return []EnumOption{
		{Value: string(WeekendFriSat), Label: "Friday + Saturday"},
		{Value: string(WeekendSatSun), Label: "Saturday + Sunday"},
	}
}

type MissedArrivalPolicy string

const (
	MissedArrivalMarkNoShow        MissedArrivalPolicy = "mark_no_show"
	MissedArrivalKeepAsLateArrival MissedArrivalPolicy = "keep_as_late_arrival"
)

type OverdueDeparturePolicy string

const (
	OverdueDepartureExtendOneNight OverdueDeparturePolicy = "extend_one_night"
	OverdueDepartureBlock          OverdueDeparturePolicy = "block"
)

type OwnerRevenueBase string

const (
	RevenueBaseBeforeOTA OwnerRevenueBase = "before_ota"
	RevenueBaseAfterOTA  OwnerRevenueBase = "after_ota"
)

func (b OwnerRevenueBase) Label() string {
	switch b {
	case RevenueBaseBeforeOTA:
		return "Before OTA commission"
	case RevenueBaseAfterOTA:
		return "After OTA commission"
	default:
		return string(b)
	}
}

func IsValidOwnerRevenueBase(b OwnerRevenueBase) bool {
	return b == RevenueBaseBeforeOTA || b == RevenueBaseAfterOTA
}

func OwnerRevenueBaseOptions() []EnumOption {
	return []EnumOption{
		{Value: string(RevenueBaseBeforeOTA), Label: RevenueBaseBeforeOTA.Label()},
		{Value: string(RevenueBaseAfterOTA), Label: RevenueBaseAfterOTA.Label()},
	}
}

type PropertySetting struct {
	MigrationWindowDays              int                    `json:"migration_window_days" db:",default"`
	AgentDepositPercent              int                    `json:"agent_deposit_percent" db:",default"`
	AgentDepositHours                int                    `json:"agent_deposit_hours" db:",default"`
	AgentFullPaymentDays             int                    `json:"agent_full_payment_days" db:",default"`
	ID                               int64                  `json:"id"`
	PropertyID                       int64                  `json:"property_id"`
	TimeZone                         string                 `json:"time_zone" db:",default"`
	DefaultLocale                    Locale                 `json:"default_locale" db:",default"`
	CheckInTime                      string                 `json:"check_in_time" db:",default"`
	CheckOutTime                     string                 `json:"check_out_time" db:",default"`
	AutoAssignUnits                  bool                   `json:"auto_assign_units" db:",default"`
	WeekendNights                    WeekendNights          `json:"weekend_nights" db:",default"`
	MissedArrivalPolicy              MissedArrivalPolicy    `json:"missed_arrival_policy" db:",default"`
	OverdueDeparturePolicy           OverdueDeparturePolicy `json:"overdue_departure_policy" db:",default"`
	AllowSupportAccess               bool                   `json:"allow_support_access" db:",default"`
	AllowSupportMoneyCorrections     bool                   `json:"allow_support_money_corrections" db:",default"`
	UnitOwnerShowAmounts             bool                   `json:"unit_owner_show_amounts" db:",default"`
	OwnerRevenueBase                 OwnerRevenueBase       `json:"owner_revenue_base" db:",default"`
	OwnerDefaultManagementFeePercent numeric.Decimal        `json:"owner_default_management_fee_percent" db:",default"`
	AIOpenAIKeyEncrypted             *string                `json:"-" db:"ai_openai_key_encrypted"`
	AIKeyStatus                      *AIKeyStatus           `json:"ai_key_status" db:"ai_key_status"`
	AIKeyCheckedAt                   *time.Time             `json:"ai_key_checked_at" db:"ai_key_checked_at"`
	AIMonthlyCapMicros               *int64                 `json:"ai_monthly_cap_micros" db:"ai_monthly_cap_micros"`
	AICapWarnedAt                    *time.Time             `json:"ai_cap_warned_at" db:"ai_cap_warned_at"`
	AIHandoverMessage                *string                `json:"ai_handover_message" db:"ai_handover_message"`
	DoorLockTTLockEnabled            bool                   `json:"door_lock_ttlock_enabled" db:"door_lock_ttlock_enabled,default"`
	DoorLockELockEnabled             bool                   `json:"door_lock_elock_enabled" db:"door_lock_elock_enabled,default"`
	KioskWalkInEnabled               bool                   `json:"kiosk_walk_in_enabled" db:",default"`
	KioskIdleTimeoutSeconds          int                    `json:"kiosk_idle_timeout_seconds" db:",default"`
	IDDocumentRetentionDays          *int                   `json:"id_document_retention_days"`
	CreatedAt                        time.Time              `json:"created_at"`
	UpdatedAt                        time.Time              `json:"updated_at"`
}
