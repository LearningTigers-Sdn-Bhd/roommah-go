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

type AITool string

const (
	AIToolPropertyFacts       AITool = "PropertyFacts"
	AIToolCheckUnitsAndPrices AITool = "CheckUnitsAndPrices"
	AIToolSendQuoteLink       AITool = "SendQuoteLink"
	AIToolReadMyStay          AITool = "ReadMyStay"
	AIToolMakeGuestRequest    AITool = "MakeGuestRequest"
	AIToolHandOver            AITool = "HandOver"
	AIToolDailyNumbers        AITool = "DailyNumbers"
	AIToolHowTo               AITool = "HowTo"
)

func ParseAITool(raw string) (AITool, bool) {
	switch AITool(raw) {
	case AIToolPropertyFacts, AIToolCheckUnitsAndPrices, AIToolSendQuoteLink,
		AIToolReadMyStay, AIToolMakeGuestRequest, AIToolHandOver,
		AIToolDailyNumbers, AIToolHowTo:
		return AITool(raw), true
	default:
		return "", false
	}
}

func (t AITool) Label() string {
	switch t {
	case AIToolPropertyFacts:
		return "Property facts"
	case AIToolCheckUnitsAndPrices:
		return "Check units and prices"
	case AIToolSendQuoteLink:
		return "Send a quote link"
	case AIToolReadMyStay:
		return "Read my stay"
	case AIToolMakeGuestRequest:
		return "Make a guest request"
	case AIToolHandOver:
		return "Hand over"
	case AIToolDailyNumbers:
		return "Daily numbers"
	case AIToolHowTo:
		return "How-to"
	default:
		return string(t)
	}
}
