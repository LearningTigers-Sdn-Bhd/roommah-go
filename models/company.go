package models

import (
	"time"

	"go.laravel.com/numeric"
)

type Company struct {
	ID                      int64            `json:"id"`
	PropertyID              int64            `json:"property_id"`
	Name                    string           `json:"name"`
	Type                    CompanyType      `json:"type" db:",default"`
	Market                  *CompanyMarket   `json:"market"`
	BRN                     *string          `json:"brn"`
	TIN                     *string          `json:"tin"`
	SSTRegistrationNumber   *string          `json:"sst_registration_number"`
	ContactEmail            *string          `json:"contact_email"`
	ContactPhone            *string          `json:"contact_phone"`
	BillingAddressLine1     *string          `json:"billing_address_line1"`
	BillingAddressLine2     *string          `json:"billing_address_line2"`
	BillingCity             *string          `json:"billing_city"`
	BillingStateCode        *string          `json:"billing_state_code"`
	BillingPostalCode       *string          `json:"billing_postal_code"`
	BillingCountryCode      *string          `json:"billing_country_code"`
	CreditLimit             *numeric.Decimal `json:"credit_limit"`
	PaymentTermsDays        *int             `json:"payment_terms_days"`
	Status                  CompanyStatus    `json:"status" db:",default"`
	DirectBillEnabled       bool             `json:"direct_bill_enabled"`
	PaysCollectedTaxes      bool             `json:"pays_collected_taxes" db:",default"`
	PaymentScheduleEnabled  bool             `json:"payment_schedule_enabled"`
	AgentDepositPercent     *int             `json:"agent_deposit_percent"`
	AgentDepositHours       *int             `json:"agent_deposit_hours"`
	AgentFullPaymentDays    *int             `json:"agent_full_payment_days"`
	PortalCancelCutoffDays  *int             `json:"portal_cancel_cutoff_days"`
	ProfileManagedByCompany bool             `json:"profile_managed_by_company" db:",default"`
	CreatedAt               time.Time        `json:"created_at"`
	UpdatedAt               time.Time        `json:"updated_at"`

	Property *Property `json:"property,omitzero" model:"belongs_to"`
}

func (c Company) HasPaymentSchedule() bool {
	return c.PaymentScheduleEnabled && !c.DirectBillEnabled
}
