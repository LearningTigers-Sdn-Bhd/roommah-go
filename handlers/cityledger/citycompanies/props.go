package citycompanies

import (
	"context"
	"fmt"

	"app/actions/core"
	"app/actions/ledger"
	"app/models"
)

type CompanyRow struct {
	Exposure          string       `json:"exposure"`
	OverLimit         bool         `json:"overLimit"`
	ID                int64        `json:"id"`
	Name              string       `json:"name"`
	Type              string       `json:"type"`
	TypeLabel         string       `json:"typeLabel"`
	Market            *string      `json:"market"`
	MarketLabel       *string      `json:"marketLabel"`
	CreditLimit       *string      `json:"creditLimit"`
	PaymentTermsDays  *int         `json:"paymentTermsDays"`
	DirectBillEnabled bool         `json:"directBillEnabled"`
	Status            models.Badge `json:"status"`
	ShowURL           string       `json:"showUrl"`
}

type CompanyDetail struct {
	Credit                  ledger.CreditExposure `json:"credit"`
	ID                      int64                 `json:"id"`
	Name                    string                `json:"name"`
	Type                    string                `json:"type"`
	TypeLabel               string                `json:"typeLabel"`
	Market                  *string               `json:"market"`
	MarketLabel             *string               `json:"marketLabel"`
	ContactEmail            *string               `json:"contactEmail"`
	ContactPhone            *string               `json:"contactPhone"`
	BRN                     *string               `json:"brn"`
	TIN                     *string               `json:"tin"`
	SSTRegistrationNumber   *string               `json:"sstRegistrationNumber"`
	BillingAddressLine1     *string               `json:"billingAddressLine1"`
	BillingAddressLine2     *string               `json:"billingAddressLine2"`
	BillingCity             *string               `json:"billingCity"`
	BillingStateCode        *string               `json:"billingStateCode"`
	BillingPostalCode       *string               `json:"billingPostalCode"`
	BillingCountryCode      *string               `json:"billingCountryCode"`
	BillingAddress          string                `json:"billingAddress"`
	CreditLimit             *string               `json:"creditLimit"`
	PaymentTermsDays        *int                  `json:"paymentTermsDays"`
	DirectBillEnabled       bool                  `json:"directBillEnabled"`
	PaysCollectedTaxes      bool                  `json:"paysCollectedTaxes"`
	PaymentScheduleEnabled  bool                  `json:"paymentScheduleEnabled"`
	AgentDepositPercent     *int                  `json:"agentDepositPercent"`
	AgentDepositHours       *int                  `json:"agentDepositHours"`
	AgentFullPaymentDays    *int                  `json:"agentFullPaymentDays"`
	ProfileManagedByCompany bool                  `json:"profileManagedByCompany"`
	Status                  models.Badge          `json:"status"`
}

func BuildRow(code string, c models.Company) CompanyRow {
	var market, marketLabel *string
	if c.Market != nil {
		v := string(*c.Market)
		l := c.Market.Label()
		market, marketLabel = &v, &l
	}
	var limit *string
	if c.CreditLimit != nil {
		s := c.CreditLimit.Round(2).String()
		limit = &s
	}
	return CompanyRow{
		ID: c.ID, Name: c.Name, Type: string(c.Type), TypeLabel: c.Type.Label(),
		Market: market, MarketLabel: marketLabel, CreditLimit: limit,
		PaymentTermsDays: c.PaymentTermsDays, DirectBillEnabled: c.DirectBillEnabled,
		Status:  c.Status.Badge(),
		ShowURL: fmt.Sprintf("%s/%d", baseURL(code), c.ID),
	}
}

func BuildDetail(code string, c models.Company) CompanyDetail {
	row := BuildRow(code, c)
	return CompanyDetail{
		ID: c.ID, Name: c.Name, Type: row.Type, TypeLabel: row.TypeLabel,
		Market: row.Market, MarketLabel: row.MarketLabel,
		ContactEmail: c.ContactEmail, ContactPhone: c.ContactPhone,
		BRN: c.BRN, TIN: c.TIN, SSTRegistrationNumber: c.SSTRegistrationNumber,
		BillingAddressLine1: c.BillingAddressLine1, BillingAddressLine2: c.BillingAddressLine2,
		BillingCity: c.BillingCity, BillingStateCode: c.BillingStateCode,
		BillingPostalCode: c.BillingPostalCode, BillingCountryCode: c.BillingCountryCode,
		BillingAddress: core.FormatBillingAddress(
			c.BillingAddressLine1, c.BillingAddressLine2, c.BillingPostalCode,
			c.BillingCity, c.BillingStateCode, c.BillingCountryCode,
		),
		CreditLimit: row.CreditLimit, PaymentTermsDays: c.PaymentTermsDays,
		DirectBillEnabled: c.DirectBillEnabled, PaysCollectedTaxes: c.PaysCollectedTaxes,
		PaymentScheduleEnabled: c.PaymentScheduleEnabled, AgentDepositPercent: c.AgentDepositPercent,
		AgentDepositHours: c.AgentDepositHours, AgentFullPaymentDays: c.AgentFullPaymentDays,
		ProfileManagedByCompany: c.ProfileManagedByCompany, Status: row.Status,
	}
}

func (c *CompanyDetail) LoadCredit(ctx context.Context, propertyID int64) error {
	exposure, err := ledger.CompanyCreditExposure(ctx, propertyID, c.ID)
	c.Credit = exposure
	return err
}

func CompanyURLs(code string, companyID int64) map[string]string {
	root := fmt.Sprintf("%s/%d", baseURL(code), companyID)
	return map[string]string{
		"index":        baseURL(code),
		"details":      root,
		"credit":       root + "/credit",
		"rates":        root + "/rates",
		"portal":       root + "/portal",
		"payments":     root + "/payments",
		"paymentSlips": root + "/payment-slips",
		"statement":    root + "/statement",
		"saveDetail":   root + "/details",
		"saveBill":     root + "/billing",
		"saveCredit":   root + "/credit",
		"suspend":      root + "/suspend",
		"reactivate":   root + "/reactivate",
	}
}

func baseURL(code string) string {
	return "/p/" + code + "/finance/city-ledger/companies"
}
