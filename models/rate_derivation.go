package models

type RateDerivation string

const (
	DeriveRatePercent RateDerivation = "percent"
	DeriveRateAmount  RateDerivation = "amount"
)
