package models

import (
	"time"

	"go.laravel.com/numeric"
)

type UnitRevenuePolicyType string

const (
	PolicyNoShow         UnitRevenuePolicyType = "no_show"
	PolicyCancellation   UnitRevenuePolicyType = "cancellation"
	PolicyEarlyDeparture UnitRevenuePolicyType = "early_departure"
	PolicyLateCheckout   UnitRevenuePolicyType = "late_checkout"
)

type PolicyChargeType string

const (
	PolicyFree    PolicyChargeType = "free"
	PolicyPercent PolicyChargeType = "percent"
	PolicyFixed   PolicyChargeType = "fixed"
	PolicyNights  PolicyChargeType = "nights"
)

type UnitRevenuePolicy struct {
	ID          int64                 `json:"id"`
	PropertyID  int64                 `json:"property_id"`
	PolicyType  UnitRevenuePolicyType `json:"policy_type"`
	ChargeType  PolicyChargeType      `json:"charge_type" db:",default"`
	ChargeValue numeric.Decimal       `json:"charge_value" db:",default"`
	Description *string               `json:"description"`
	CreatedAt   time.Time             `json:"created_at"`
	UpdatedAt   time.Time             `json:"updated_at"`
}
