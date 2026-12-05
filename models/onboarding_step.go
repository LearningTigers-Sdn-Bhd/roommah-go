package models

type OnboardingStep string

const (
	OnboardingBasics     OnboardingStep = "basics"
	OnboardingUnitTypes  OnboardingStep = "unit-types"
	OnboardingUnits      OnboardingStep = "units"
	OnboardingRates      OnboardingStep = "rates"
	OnboardingTaxes      OnboardingStep = "taxes"
	OnboardingPayments   OnboardingStep = "payment-methods"
	OnboardingCheckIn    OnboardingStep = "check-in"
	OnboardingHouseRules OnboardingStep = "house-rules"
	OnboardingDoorLocks  OnboardingStep = "door-locks"
	OnboardingChannels   OnboardingStep = "channels"
	OnboardingReview     OnboardingStep = "review"
)
