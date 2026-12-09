package models

type AIThreadStatus string

const (
	AIThreadOpen      AIThreadStatus = "open"
	AIThreadEscalated AIThreadStatus = "escalated"
	AIThreadClosed    AIThreadStatus = "closed"
)

func (s AIThreadStatus) CanTransitionTo(next AIThreadStatus) bool {
	switch s {
	case AIThreadOpen:
		return next == AIThreadEscalated || next == AIThreadClosed
	case AIThreadEscalated:
		return next == AIThreadOpen || next == AIThreadClosed
	default:
		return false
	}
}

func (s AIThreadStatus) Badge() Badge {
	switch s {
	case AIThreadEscalated:
		return Badge{Value: string(s), Label: "Handed over", Tone: ToneWarning}
	case AIThreadClosed:
		return Badge{Value: string(s), Label: "Closed", Tone: ToneNeutral}
	default:
		return Badge{Value: string(s), Label: "Open", Tone: ToneInfo}
	}
}
