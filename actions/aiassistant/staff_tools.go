package aiassistant

import (
	"context"
	_ "embed"
	"encoding/json"
	"strings"
	"unicode"

	"app/actions/core"
	"app/actions/reports"
	"app/models"
)

func (a *agentTurn) dailyNumbers(ctx context.Context) (any, error) {
	allowed, err := core.UserHasPropertyPermission(ctx, a.property.ID, *a.thread.UserID, models.PermReportsView)
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, toolRefusal("Your role needs access to Reports to see the daily numbers.")
	}
	filters := reports.Filters{From: a.property.BusinessDate, To: a.property.BusinessDate}
	counts := make(map[string]int)
	for _, key := range []string{"arrivals", "departures", "in-house", "outstanding-balance"} {
		report, _ := reports.Find(key)
		result, err := reports.Build(ctx, a.property, report, filters)
		if err != nil {
			return nil, err
		}
		for _, section := range result.Sections {
			counts[key] += len(section.Rows)
		}
	}
	return map[string]any{"business_date": a.property.BusinessDate.String(), "counts": counts}, nil
}

//go:embed staff_guide.md
var staffGuide string

func howTo(raw string) (any, error) {
	var args struct{ Query string }
	if err := json.Unmarshal([]byte(raw), &args); err != nil || strings.TrimSpace(args.Query) == "" {
		return nil, errToolArguments
	}
	terms := strings.FieldsFunc(strings.ToLower(args.Query), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) })
	matches := make([]string, 0, 3)
	for _, section := range strings.Split(staffGuide, "\n\n") {
		text := strings.ToLower(section)
		for _, term := range terms {
			if len(term) >= 4 && strings.Contains(text, term) {
				matches = append(matches, strings.TrimSpace(section))
				break
			}
		}
		if len(matches) == 3 {
			break
		}
	}
	return matches, nil
}
