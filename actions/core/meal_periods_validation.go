package core

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"go.laravel.com/validation"

	"app/models"
)

var mealTimePattern = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)

func normalizeMealPeriodInputs(input []MealPeriodInput) []MealPeriodInput {
	if input == nil {
		return nil
	}
	out := make([]MealPeriodInput, len(input))
	for i, row := range input {
		out[i] = MealPeriodInput{
			ID:       row.ID,
			Name:     strings.TrimSpace(row.Name),
			StartsAt: strings.TrimSpace(row.StartsAt),
			EndsAt:   strings.TrimSpace(row.EndsAt),
			Active:   row.Active,
		}
	}
	return out
}

func indexMealPeriods(existing []models.MealPeriod) map[int64]models.MealPeriod {
	out := make(map[int64]models.MealPeriod, len(existing))
	for _, p := range existing {
		out[p.ID] = p
	}
	return out
}

func validateMealPeriods(rows []MealPeriodInput, existingByID map[int64]models.MealPeriod) validation.Errors {
	var errs validation.Errors
	if rows == nil {
		errs.Add("meal_periods", "The meal periods list is required.")
		return errs
	}
	if len(rows) > MaxMealPeriods {
		errs.Add("meal_periods", fmt.Sprintf("A property may have at most %d meal periods.", MaxMealPeriods))
		return errs
	}
	nameCounts := countMealPeriodNames(rows)
	seenIDs := make(map[int64]bool, len(rows))
	for i, row := range rows {
		validateMealPeriodRow(i, row, existingByID, seenIDs, nameCounts, &errs)
	}
	if len(errs) == 0 {
		for _, pos := range MealPeriodOverlappingPositions(rows) {
			errs.Add(fmt.Sprintf("meal_periods.%d.ends_at", pos), "These times overlap another active meal period.")
		}
	}
	return errs
}

func countMealPeriodNames(rows []MealPeriodInput) map[string]int {
	counts := make(map[string]int, len(rows))
	for _, row := range rows {
		if row.Name != "" {
			counts[strings.ToLower(row.Name)]++
		}
	}
	return counts
}

func validateMealPeriodRow(
	index int,
	row MealPeriodInput,
	existingByID map[int64]models.MealPeriod,
	seenIDs map[int64]bool,
	nameCounts map[string]int,
	errs *validation.Errors,
) {
	prefix := fmt.Sprintf("meal_periods.%d.", index)
	if row.ID != nil {
		if _, ok := existingByID[*row.ID]; !ok {
			errs.Add(prefix+"id", "This meal period no longer exists.")
		} else if seenIDs[*row.ID] {
			errs.Add(prefix+"id", "Duplicate meal period.")
		} else {
			seenIDs[*row.ID] = true
		}
	}
	switch {
	case row.Name == "":
		errs.Add(prefix+"name", "Enter a meal period name.")
	case utf8.RuneCountInString(row.Name) > 100:
		errs.Add(prefix+"name", "Name must be at most 100 characters.")
	case nameCounts[strings.ToLower(row.Name)] > 1:
		errs.Add(prefix+"name", "Another meal period already uses this name.")
	}
	startOK := mealTimePattern.MatchString(row.StartsAt)
	if row.StartsAt == "" || !startOK {
		errs.Add(prefix+"starts_at", "Enter a valid start time in HH:MM format.")
	}
	endOK := mealTimePattern.MatchString(row.EndsAt)
	if row.EndsAt == "" || !endOK {
		errs.Add(prefix+"ends_at", "Enter a valid end time in HH:MM format.")
	} else if startOK && row.EndsAt <= row.StartsAt {
		errs.Add(prefix+"ends_at", "End time must be after start time.")
	}
}

func containsAllMealPeriodIDs(rows []MealPeriodInput, existingByID map[int64]models.MealPeriod) bool {
	kept := 0
	for _, row := range rows {
		if row.ID == nil {
			continue
		}
		if _, ok := existingByID[*row.ID]; !ok {
			return false
		}
		kept++
	}
	return kept == len(existingByID)
}
