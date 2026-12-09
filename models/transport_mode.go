package models

type TransportMode string

const (
	TransportBoat TransportMode = "boat"
	TransportRoad TransportMode = "road"
)

func (m TransportMode) Valid() bool { return m == TransportBoat || m == TransportRoad }

func (m TransportMode) Label() string {
	if m == TransportBoat {
		return "Boat"
	}
	return "Road"
}

func (m TransportMode) FeatureLabel() string {
	if m == TransportBoat {
		return "Boats"
	}
	return "Land transfers"
}

func (m TransportMode) PerPersonLabel() string {
	if m == TransportBoat {
		return "Scheduled boat"
	}
	return "Shared"
}

func (m TransportMode) PrivateLabel() string {
	if m == TransportBoat {
		return "Charter"
	}
	return "Private vehicle"
}

func (m TransportMode) ChargeTypes() []TransportChargeType {
	if m == TransportBoat {
		return []TransportChargeType{ChargePerPerson, ChargePrivate, ChargeOwn}
	}
	return []TransportChargeType{ChargePerPerson, ChargePrivate, ChargeIncluded}
}

func (m TransportMode) ChargeTypeOptions() []EnumOption {
	types := m.ChargeTypes()
	out := make([]EnumOption, len(types))
	for i, t := range types {
		out[i] = EnumOption{Value: string(t), Label: t.Label(m)}
	}
	return out
}
