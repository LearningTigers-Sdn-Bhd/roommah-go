package models

import (
	"time"

	"go.laravel.com/date"
)

type AccountingConnection struct {
	ID                  int64      `json:"-"`
	PropertyID          int64      `json:"-"`
	TokenEncrypted      string     `json:"-"`
	SubdomainEncrypted  string     `json:"-"`
	Sandbox             bool       `json:"sandbox"`
	GuestAccountCode    string     `json:"guest_account_code"`
	Enabled             bool       `json:"enabled"`
	EnabledAt           *time.Time `json:"enabled_at"`
	PushCompanyBilling  bool       `json:"push_company_billing"`
	CompanyBillingSince *date.Date `json:"company_billing_since"`
	LastError           *string    `json:"last_error"`
	LastTestedAt        *time.Time `json:"last_tested_at"`
	UpdatedAt           time.Time  `json:"-"`
}

func (c AccountingConnection) HasCredentials() bool {
	return c.TokenEncrypted != "" && c.SubdomainEncrypted != ""
}

func (c AccountingConnection) SetupStatus() string {
	switch {
	case !c.HasCredentials():
		return "Not connected"
	case c.LastError != nil:
		return "Needs attention"
	case c.Enabled:
		return "Live"
	default:
		return "Ready"
	}
}
