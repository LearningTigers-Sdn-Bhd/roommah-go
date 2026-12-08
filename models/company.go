package models

import "time"

type Company struct {
	ID                     int64         `json:"id"`
	PropertyID             int64         `json:"property_id"`
	Name                   string        `json:"name"`
	ContactEmail           *string       `json:"contact_email"`
	Status                 CompanyStatus `json:"status" db:",default"`
	DirectBillEnabled      bool          `json:"direct_bill_enabled"`
	PaysCollectedTaxes     bool          `json:"pays_collected_taxes" db:",default"`
	PaymentScheduleEnabled bool          `json:"payment_schedule_enabled"`
	AgentDepositPercent    *int          `json:"agent_deposit_percent"`
	AgentDepositHours      *int          `json:"agent_deposit_hours"`
	AgentFullPaymentDays   *int          `json:"agent_full_payment_days"`
	CreatedAt              time.Time     `json:"created_at"`
	UpdatedAt              time.Time     `json:"updated_at"`
}

func (c Company) HasPaymentSchedule() bool {
	return c.PaymentScheduleEnabled && !c.DirectBillEnabled
}
