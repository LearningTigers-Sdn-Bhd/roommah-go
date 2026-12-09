package models

type TransportChargeType string

const (
	ChargePerPerson TransportChargeType = "per_person"
	ChargePrivate   TransportChargeType = "private"
	ChargeIncluded  TransportChargeType = "included"
	ChargeOwn       TransportChargeType = "own"
)

func (t TransportChargeType) Label(m TransportMode) string {
	switch t {
	case ChargePerPerson:
		return m.PerPersonLabel()
	case ChargePrivate:
		return m.PrivateLabel()
	case ChargeIncluded:
		return "In package"
	case ChargeOwn:
		return "Own boat"
	default:
		return string(t)
	}
}
