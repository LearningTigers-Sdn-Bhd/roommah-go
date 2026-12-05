package models

import "time"

type EInvoiceSetting struct {
	SupplierName         string     `json:"supplier_name"`
	SupplierTIN          string     `json:"supplier_tin"`
	SupplierBRN          string     `json:"supplier_brn"`
	SupplierStreet       string     `json:"supplier_street"`
	SupplierCity         string     `json:"supplier_city"`
	SupplierPostcode     string     `json:"supplier_postcode"`
	SupplierState        string     `json:"supplier_state"`
	SupplierEmail        string     `json:"supplier_email"`
	SupplierPhone        string     `json:"supplier_phone"`
	ID                   int64      `json:"-"`
	PropertyID           int64      `json:"-"`
	Enabled              bool       `json:"enabled"`
	SendOnClose          bool       `json:"send_on_close"`
	Consolidate          bool       `json:"consolidate"`
	EnabledAt            *time.Time `json:"enabled_at"`
	Sandbox              bool       `json:"sandbox"`
	ClientIDEncrypted    string     `json:"-"`
	SecretEncrypted      string     `json:"-"`
	CertificateEncrypted string     `json:"-"`
	SigningKeyEncrypted  string     `json:"-"`
	MSIC                 string     `json:"msic"`
	BusinessDescription  string     `json:"business_description"`
	SSTNumber            string     `json:"sst_number"`
	TourismTaxNumber     string     `json:"tourism_tax_number"`
	LastTestedAt         *time.Time `json:"last_tested_at"`
}

func (s EInvoiceSetting) HasCredentials() bool {
	return s.ClientIDEncrypted != "" && s.SecretEncrypted != "" &&
		s.CertificateEncrypted != "" && s.SigningKeyEncrypted != ""
}

func (EInvoiceSetting) TableName() string { return "e_invoice_settings" }
