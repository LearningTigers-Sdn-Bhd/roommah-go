package models

import "time"

type RoutingRuleSource string

const (
	RoutingByBillingMode RoutingRuleSource = "billing_mode"
	RoutingManual        RoutingRuleSource = "manual"
)

type FolioRoutingRule struct {
	ID                int64                `json:"id"`
	StayGroupID       int64                `json:"stay_group_id"`
	StayID            *int64               `json:"stay_id"`
	Category          *TransactionCategory `json:"category"`
	TransactionCodeID *int64               `json:"transaction_code_id"`
	TargetFolioID     int64                `json:"target_folio_id"`
	Source            RoutingRuleSource    `json:"source"`
	CreatedAt         time.Time            `json:"created_at"`
	UpdatedAt         time.Time            `json:"updated_at"`
}
