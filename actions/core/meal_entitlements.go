package core

import (
	"cmp"
	"slices"
	"strings"

	"go.laravel.com/date"

	"app/models"
)

type MealEntitlement struct {
	Date         date.Date `json:"date"`
	MealPeriodID int64     `json:"meal_period_id"`
	Guests       int       `json:"guests"`
}

type entitlementEntry struct {
	date     date.Date
	startsAt string
	periodID int64
}

func NewMealInclusion(period models.MealPeriod, startsOn models.InclusionStart, endsOn models.InclusionEnd) models.MealInclusion {
	return models.MealInclusion{
		MealPeriodID:       period.ID,
		MealPeriodStartsAt: period.StartsAt,
		MealPeriodEndsAt:   period.EndsAt,
		StartsOn:           startsOn,
		EndsOn:             endsOn,
	}
}

func MealCountsOnArrival(arrivalTime, endsAt string) bool {
	return timeHHMM(arrivalTime) < timeHHMM(endsAt)
}

func MealCountsOnDeparture(departureTime, startsAt string) bool {
	return timeHHMM(departureTime) > timeHHMM(startsAt)
}

func ResolveMealEntitlements(
	arrival, departure date.Date,
	guests int,
	inclusions []models.MealInclusion,
	arrivalTime, departureTime *string,
) []MealEntitlement {
	if guests < 1 || len(inclusions) == 0 {
		return []MealEntitlement{}
	}
	entries := collectEntitlementEntries(arrival, departure, inclusions, arrivalTime, departureTime)
	slices.SortFunc(entries, compareEntitlementEntries)
	out := make([]MealEntitlement, len(entries))
	for i, e := range entries {
		out[i] = MealEntitlement{Date: e.date, MealPeriodID: e.periodID, Guests: guests}
	}
	return out
}

func MealPlanLabel(periods []models.MealPeriod) string {
	unique := make(map[int64]models.MealPeriod, len(periods))
	for _, p := range periods {
		unique[p.ID] = p
	}
	list := make([]models.MealPeriod, 0, len(unique))
	for _, p := range unique {
		list = append(list, p)
	}
	slices.SortFunc(list, func(a, b models.MealPeriod) int {
		if c := strings.Compare(timeHHMM(a.StartsAt), timeHHMM(b.StartsAt)); c != 0 {
			return c
		}
		return cmp.Compare(a.ID, b.ID)
	})
	names := make([]string, len(list))
	for i, p := range list {
		names[i] = p.Name
	}
	return strings.Join(names, ", ")
}

func collectEntitlementEntries(
	arrival, departure date.Date,
	inclusions []models.MealInclusion,
	arrivalTime, departureTime *string,
) []entitlementEntry {
	type entitlementKey struct {
		date     date.Date
		periodID int64
	}
	seen := make(map[entitlementKey]entitlementEntry)
	for _, inc := range inclusions {
		first := inc.StartsOn.FirstDate(arrival)
		last := inc.EndsOn.LastDate(departure)
		for day := first; !day.After(last); day = day.AddDays(1) {
			if arrivalTime != nil && day == arrival && !MealCountsOnArrival(*arrivalTime, inc.MealPeriodEndsAt) {
				continue
			}
			if departureTime != nil && day == departure && !MealCountsOnDeparture(*departureTime, inc.MealPeriodStartsAt) {
				continue
			}
			key := entitlementKey{date: day, periodID: inc.MealPeriodID}
			seen[key] = entitlementEntry{date: day, startsAt: timeHHMM(inc.MealPeriodStartsAt), periodID: inc.MealPeriodID}
		}
	}
	entries := make([]entitlementEntry, 0, len(seen))
	for _, e := range seen {
		entries = append(entries, e)
	}
	return entries
}

func compareEntitlementEntries(a, b entitlementEntry) int {
	if c := compareDates(a.date, b.date); c != 0 {
		return c
	}
	if c := strings.Compare(a.startsAt, b.startsAt); c != 0 {
		return c
	}
	return cmp.Compare(a.periodID, b.periodID)
}

func timeHHMM(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if len(trimmed) >= 5 {
		return trimmed[:5]
	}
	return trimmed
}

func compareDates(a, b date.Date) int {
	if a.Before(b) {
		return -1
	}
	if a.After(b) {
		return 1
	}
	return 0
}
