package models

type AIOutcome string

const (
	AIOutcomeAnswered   AIOutcome = "answered"
	AIOutcomeQuoteSent  AIOutcome = "quote-sent"
	AIOutcomeBooked     AIOutcome = "booked"
	AIOutcomeEscalated  AIOutcome = "escalated"
	AIOutcomeRefused    AIOutcome = "refused"
	AIOutcomeFailed     AIOutcome = "failed"
	AIOutcomeCapReached AIOutcome = "cap-reached"
)

func AllAIOutcomes() []AIOutcome {
	return []AIOutcome{
		AIOutcomeAnswered,
		AIOutcomeQuoteSent,
		AIOutcomeBooked,
		AIOutcomeEscalated,
		AIOutcomeRefused,
		AIOutcomeFailed,
		AIOutcomeCapReached,
	}
}

func (o AIOutcome) Label() string {
	switch o {
	case AIOutcomeAnswered:
		return "Answered"
	case AIOutcomeQuoteSent:
		return "Quote sent"
	case AIOutcomeBooked:
		return "Booked"
	case AIOutcomeEscalated:
		return "Handed over"
	case AIOutcomeRefused:
		return "Refused"
	case AIOutcomeFailed:
		return "Failed"
	case AIOutcomeCapReached:
		return "Cap reached"
	default:
		return string(o)
	}
}

func (o AIOutcome) Tone() Tone {
	switch o {
	case AIOutcomeAnswered:
		return ToneNeutral
	case AIOutcomeQuoteSent:
		return ToneInfo
	case AIOutcomeBooked:
		return ToneSuccess
	case AIOutcomeEscalated, AIOutcomeCapReached:
		return ToneWarning
	case AIOutcomeRefused, AIOutcomeFailed:
		return ToneDanger
	default:
		return ToneNeutral
	}
}

func (o AIOutcome) Badge() Badge {
	return Badge{Value: string(o), Label: o.Label(), Tone: o.Tone()}
}
