package models

type FreeStayKind string

const (
	StayStandard      FreeStayKind = "standard"
	StayComplimentary FreeStayKind = "complimentary"
	StayOwnerUse      FreeStayKind = "owner_use"
)

func (k FreeStayKind) Label() string {
	switch k {
	case StayComplimentary:
		return "Complimentary"
	case StayOwnerUse:
		return "Owner use"
	default:
		return "Standard"
	}
}

func StayKindOptions() []EnumOption {
	return []EnumOption{
		{Value: string(StayStandard), Label: StayStandard.Label()},
		{Value: string(StayComplimentary), Label: StayComplimentary.Label()},
		{Value: string(StayOwnerUse), Label: StayOwnerUse.Label()},
	}
}

func (s Stay) IsFree() bool {
	return s.FreeStayKind == StayOwnerUse || s.FreeStayKind == StayComplimentary
}
