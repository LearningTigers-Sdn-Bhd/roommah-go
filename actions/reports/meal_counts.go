package reports

import (
	"context"
	"fmt"
	"strconv"

	"go.laravel.com/date"

	"app/actions/core"
	"app/models"
	"app/services"
)

const (
	MealCountsKey   = "meal-counts"
	MealCountsTitle = "Meal counts"
)

type DatePreset struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	From  string `json:"from"`
	To    string `json:"to"`
}

func MealCountsPresets(businessDate date.Date) []DatePreset {
	weekday := int(businessDate.Weekday())
	mondayOffset := (weekday + 6) % 7
	thisWeek := businessDate.AddDays(-mondayOffset)
	nextWeek := thisWeek.AddDays(7)
	tomorrow := businessDate.AddDays(1)
	return []DatePreset{
		{Key: "today", Label: "Today", From: businessDate.String(), To: businessDate.String()},
		{Key: "tomorrow", Label: "Tomorrow", From: tomorrow.String(), To: tomorrow.String()},
		{Key: "next-7-days", Label: "Next 7 days", From: businessDate.String(), To: businessDate.AddDays(6).String()},
		{Key: "this-week", Label: "This week", From: thisWeek.String(), To: thisWeek.AddDays(6).String()},
		{Key: "next-week", Label: "Next week", From: nextWeek.String(), To: nextWeek.AddDays(6).String()},
	}
}

func mealCountsReport(ctx context.Context, property *models.Property, f Filters) ([]Section, error) {
	inclusionsByPlan, err := loadPropertyMealInclusions(ctx, property.ID)
	if err != nil {
		return nil, err
	}
	hasMealPlans := hasAnyMealInclusions(inclusionsByPlan)
	counts, err := core.MealCountsBetween(ctx, property, f.From, f.To, inclusionsByPlan, false)
	if err != nil {
		return nil, err
	}
	counts = filterMealCountsByRowKeys(counts, f.RowKeys)
	rows := make([][]string, len(counts))
	for i, c := range counts {
		rows[i] = []string{
			c.Date.String(),
			c.MealPeriodName,
			strconv.Itoa(c.Adults),
			strconv.Itoa(c.Children),
			strconv.Itoa(c.Guests),
		}
	}
	emptyMessage := "No meals in these dates. Pick another range to see the meals to prepare."
	if !hasMealPlans {
		emptyMessage = "No rate plan includes meals. Add a meal to a rate plan to see the guests to feed."
	}
	return []Section{{
		Columns:      labels("Date|Meal|#Adults|#Children|#Total"),
		Rows:         rows,
		EmptyMessage: emptyMessage,
	}}, nil
}

func loadPropertyMealInclusions(ctx context.Context, propertyID int64) (map[int64][]models.MealInclusion, error) {
	svc := services.From(ctx)
	if svc == nil || svc.MealInclusions == nil {
		return nil, nil
	}
	return svc.MealInclusions(ctx, propertyID)
}

func hasAnyMealInclusions(inclusionsByPlan map[int64][]models.MealInclusion) bool {
	for _, list := range inclusionsByPlan {
		if len(list) > 0 {
			return true
		}
	}
	return false
}

func filterMealCountsByRowKeys(counts []core.MealCount, rowKeys []string) []core.MealCount {
	if len(rowKeys) == 0 {
		return counts
	}
	wanted := make(map[string]bool, len(rowKeys))
	for _, key := range rowKeys {
		wanted[key] = true
	}
	filtered := make([]core.MealCount, 0, len(counts))
	for _, c := range counts {
		if wanted[fmt.Sprintf("%s:%d", c.Date.String(), c.MealPeriodID)] {
			filtered = append(filtered, c)
		}
	}
	return filtered
}
