package aiassistant

import (
	"context"
	"encoding/json"
	"slices"
	"strings"

	"go.laravel.com/date"

	"app/actions/booking"
	"app/actions/core"
	"app/models"
)

// QuoteIssuer issues an actionable link from a freshly validated property quote.
type QuoteIssuer func(context.Context, models.AIThread, booking.BookingSearch, booking.BookingQuote) (string, error)

const datesAndParty = `"arrival":{"type":"string"},"departure":{"type":"string"},"adults":{"type":"integer"},"child_ages":{"type":"array","items":{"type":"integer"}}`

var checkUnitsTool = function(models.AIToolCheckUnitsAndPrices,
	"Check real availability and prices. Pass arrival and departure as YYYY-MM-DD. Supply each child's age, or an empty array for adults only.",
	`{"type":"object","properties":{`+datesAndParty+`},"required":["arrival","departure","adults","child_ages"],"additionalProperties":false}`)

var quoteLinkTool = function(models.AIToolSendQuoteLink,
	"Issue a quote link for the unit and plan the guest explicitly chose after checking availability. Confirm any change to dates or party.",
	`{"type":"object","properties":{`+datesAndParty+`,"unit_type_id":{"type":"integer"},"rate_plan_id":{"type":"integer"}},"required":["arrival","departure","adults","child_ages","unit_type_id","rate_plan_id"],"additionalProperties":false}`)

type quoteArguments struct {
	Arrival    string `json:"arrival"`
	Departure  string `json:"departure"`
	Adults     int    `json:"adults"`
	ChildAges  []int  `json:"child_ages"`
	UnitTypeID int64  `json:"unit_type_id"`
	RatePlanID int64  `json:"rate_plan_id"`
}

func (a *agentTurn) parseQuote(ctx context.Context, raw string) (quoteArguments, booking.BookingSearch, error) {
	var args quoteArguments
	if err := json.Unmarshal([]byte(raw), &args); err != nil || args.Adults < 1 || args.ChildAges == nil ||
		slices.ContainsFunc(args.ChildAges, func(age int) bool { return age < 0 || age > 17 }) {
		return args, booking.BookingSearch{}, errToolArguments
	}
	arrival, err := date.Parse(args.Arrival)
	if err != nil {
		return args, booking.BookingSearch{}, errToolArguments
	}
	departure, err := date.Parse(args.Departure)
	if err != nil {
		return args, booking.BookingSearch{}, errToolArguments
	}
	search := booking.BookingSearch{Arrival: arrival, Departure: departure, Adults: args.Adults}
	if len(args.ChildAges) == 0 {
		return args, search, nil
	}
	groups, err := core.PropertyAgeGroups(ctx, a.property.ID)
	if err != nil {
		return args, search, err
	}
	for _, age := range args.ChildAges {
		if slices.ContainsFunc(groups, func(group models.PropertyAgeGroup) bool {
			return group.MinAge <= age && age <= group.MaxAge
		}) {
			search.ChildAges = append(search.ChildAges, age)
		} else {
			search.Adults++
		}
	}
	search.Children = len(search.ChildAges)
	return args, search, nil
}

func (a *agentTurn) checkUnits(ctx context.Context, raw string) (any, error) {
	_, search, err := a.parseQuote(ctx, raw)
	if err != nil {
		return nil, err
	}
	setting, err := booking.LoadBookingWebsite(ctx, a.property.ID)
	if err != nil {
		return nil, err
	}
	offers, err := booking.SearchBookingOffers(ctx, a.property, setting, search)
	return map[string]any{"units": offers, "nights": search.Arrival.DaysUntil(search.Departure),
		"adults": search.Adults, "children": search.Children}, err
}

func (a *agentTurn) sendQuoteLink(ctx context.Context, raw string) (any, error) {
	if a.input.IssueQuote == nil {
		return nil, toolRefusal("A quote link has already been created for this message.")
	}
	args, search, err := a.parseQuote(ctx, raw)
	if err != nil {
		return nil, err
	}
	setting, err := booking.LoadBookingWebsite(ctx, a.property.ID)
	if err != nil {
		return nil, err
	}
	quote, err := booking.QuoteBooking(ctx, a.property, setting, search, args.UnitTypeID, args.RatePlanID)
	if err != nil {
		return nil, err
	}
	link, err := a.input.IssueQuote(ctx, *a.thread, search, quote)
	if err == nil && strings.TrimSpace(link) == "" {
		err = toolRefusal("The booking link could not be created.")
	}
	if err == nil {
		a.input.IssueQuote = nil
	}
	return map[string]any{"url": link, "quote": quote}, err
}
