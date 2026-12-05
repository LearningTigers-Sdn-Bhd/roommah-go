package models

type PropertyPayoutAccount struct {
	PropertyID       int64  `json:"-"`
	BankName         string `json:"bank_name"`
	Beneficiary      string `json:"beneficiary"`
	EncryptedAccount string `json:"-"`
	LastFour         string `json:"last_four"`
}
