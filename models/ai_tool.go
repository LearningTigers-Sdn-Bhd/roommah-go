package models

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
