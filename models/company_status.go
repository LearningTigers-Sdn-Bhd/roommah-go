package models

type CompanyStatus string

const (
	CompanyActive    CompanyStatus = "active"
	CompanySuspended CompanyStatus = "suspended"
)

func (s CompanyStatus) Valid() bool {
	return s == CompanyActive || s == CompanySuspended
}

func (s CompanyStatus) Label() string {
	switch s {
	case CompanyActive:
		return "Active"
	case CompanySuspended:
		return "Suspended"
	default:
		return string(s)
	}
}

func (s CompanyStatus) Tone() Tone {
	if s == CompanyActive {
		return ToneSuccess
	}
	return ToneNeutral
}

func (s CompanyStatus) Badge() Badge {
	return Badge{Value: string(s), Label: s.Label(), Tone: s.Tone()}
}

func (s CompanyStatus) CanTransitionTo(next CompanyStatus) bool {
	switch s {
	case CompanyActive:
		return next == CompanySuspended
	case CompanySuspended:
		return next == CompanyActive
	default:
		return false
	}
}
