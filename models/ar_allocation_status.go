package models

type ArAllocationStatus string

const (
	ArAllocationActive   ArAllocationStatus = "active"
	ArAllocationReversed ArAllocationStatus = "reversed"
)

func (a ArAllocation) Status() ArAllocationStatus {
	if a.ReversedAt != nil {
		return ArAllocationReversed
	}
	return ArAllocationActive
}

func (s ArAllocationStatus) Badge() Badge {
	if s == ArAllocationReversed {
		return Badge{Value: string(s), Label: "Reversed", Tone: ToneNeutral}
	}
	return Badge{Value: string(s), Label: "Active", Tone: ToneSuccess}
}
