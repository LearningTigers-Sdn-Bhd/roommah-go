package core

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"

	"app/models"
)

const MaxMealPeriods = 12

var ErrMealPeriodsStale = errors.New("the meal periods changed; reload the page and try again")

type InvalidMealPeriods struct {
	Fields validation.Errors
}

func (e *InvalidMealPeriods) Error() string {
	return "invalid meal periods"
}

type MealPeriodInput struct {
	ID       *int64 `json:"id"`
	Name     string `json:"name"`
	StartsAt string `json:"starts_at"`
	EndsAt   string `json:"ends_at"`
	Active   bool   `json:"active"`
}

type mealPeriodSnapshot struct {
	Name     string `json:"name"`
	StartsAt string `json:"starts_at"`
	EndsAt   string `json:"ends_at"`
	Active   bool   `json:"active"`
}

func SeedMealPeriods(ctx context.Context, propertyID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.SelectOne[int64](ctx, "select id from properties where id = ? for update", propertyID); err != nil {
			return err
		}
		exists, err := db.SelectOne[bool](ctx, "select exists(select 1 from meal_periods where property_id = ?)", propertyID)
		if err != nil || exists {
			return err
		}
		for _, preset := range models.AllDefaultMealPeriods() {
			row := models.MealPeriod{
				PropertyID: propertyID,
				Name:       preset.Label(),
				StartsAt:   preset.StartsAt(),
				EndsAt:     preset.EndsAt(),
				Active:     true,
			}
			if err := model.Create(ctx, &row); err != nil {
				return err
			}
		}
		return nil
	})
}

func MealPeriods(ctx context.Context, propertyID int64) ([]models.MealPeriod, error) {
	rows, err := model.Query[models.MealPeriod]().
		WhereEq("property_id", propertyID).
		OrderBy("starts_at").
		OrderBy("id").
		Get(ctx)
	if rows == nil {
		rows = []models.MealPeriod{}
	}
	return rows, err
}

func ActiveMealPeriods(ctx context.Context, propertyID int64) ([]models.MealPeriod, error) {
	rows, err := model.Query[models.MealPeriod]().
		WhereEq("property_id", propertyID).
		WhereEq("active", true).
		OrderBy("starts_at").
		OrderBy("id").
		Get(ctx)
	if rows == nil {
		rows = []models.MealPeriod{}
	}
	return rows, err
}

func MealPeriodOverlappingPositions(rows []MealPeriodInput) []int {
	positions := []int{}
	for pos, row := range rows {
		if !row.Active {
			continue
		}
		for i := range pos {
			earlier := rows[i]
			if earlier.Active && earlier.StartsAt < row.EndsAt && earlier.EndsAt > row.StartsAt {
				positions = append(positions, pos)
				break
			}
		}
	}
	return positions
}

func SaveMealPeriods(ctx context.Context, propertyID int64, actor *models.User, input []MealPeriodInput) error {
	rows := normalizeMealPeriodInputs(input)
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.SelectOne[int64](ctx, "select id from properties where id = ? for update", propertyID); err != nil {
			return err
		}
		existing, err := MealPeriods(ctx, propertyID)
		if err != nil {
			return err
		}
		existingByID := indexMealPeriods(existing)
		if errs := validateMealPeriods(rows, existingByID); len(errs) > 0 {
			return &InvalidMealPeriods{Fields: errs}
		}
		if !containsAllMealPeriodIDs(rows, existingByID) || len(MealPeriodOverlappingPositions(rows)) > 0 {
			return ErrMealPeriodsStale
		}
		return persistMealPeriodsTx(ctx, propertyID, actor, rows, existing, existingByID)
	})
}

func persistMealPeriodsTx(
	ctx context.Context,
	propertyID int64,
	actor *models.User,
	rows []MealPeriodInput,
	existing []models.MealPeriod,
	existingByID map[int64]models.MealPeriod,
) error {
	before := snapshotExistingMealPeriods(existing)
	after := snapshotInputMealPeriods(rows)
	if slices.Equal(before, after) && len(rows) == len(existing) {
		return nil
	}
	if err := freeRenamedMealPeriodsTx(ctx, propertyID, rows, existingByID); err != nil {
		return err
	}
	if err := writeMealPeriodRowsTx(ctx, propertyID, rows); err != nil {
		return err
	}
	return LogActivity(ctx, &propertyID, actor, "meal_periods.updated", "property", propertyID, map[string]any{
		"before": before, "after": after,
	})
}

// Free changed names first so two saved periods can swap names in one save.
func freeRenamedMealPeriodsTx(ctx context.Context, propertyID int64, rows []MealPeriodInput, existingByID map[int64]models.MealPeriod) error {
	for _, row := range rows {
		if row.ID != nil && existingByID[*row.ID].Name != row.Name {
			if _, err := db.Exec(ctx, "update meal_periods set name = ? where id = ? and property_id = ?",
				fmt.Sprintf("moving-%d", *row.ID), *row.ID, propertyID); err != nil {
				return err
			}
		}
	}
	return nil
}

func writeMealPeriodRowsTx(ctx context.Context, propertyID int64, rows []MealPeriodInput) error {
	for _, row := range rows {
		if row.ID == nil {
			created := models.MealPeriod{
				PropertyID: propertyID, Name: row.Name, StartsAt: row.StartsAt, EndsAt: row.EndsAt, Active: row.Active,
			}
			if err := model.Create(ctx, &created); err != nil {
				return err
			}
			continue
		}
		if _, err := db.Exec(ctx,
			"update meal_periods set name = ?, starts_at = ?, ends_at = ?, active = ?, updated_at = now() where id = ? and property_id = ?",
			row.Name, row.StartsAt, row.EndsAt, row.Active, *row.ID, propertyID); err != nil {
			return err
		}
	}
	return nil
}

func snapshotExistingMealPeriods(periods []models.MealPeriod) []mealPeriodSnapshot {
	out := make([]mealPeriodSnapshot, len(periods))
	for i, p := range periods {
		out[i] = mealPeriodSnapshot{Name: p.Name, StartsAt: p.StartsAt, EndsAt: p.EndsAt, Active: p.Active}
	}
	return out
}

func snapshotInputMealPeriods(rows []MealPeriodInput) []mealPeriodSnapshot {
	out := make([]mealPeriodSnapshot, len(rows))
	for i, r := range rows {
		out[i] = mealPeriodSnapshot{Name: r.Name, StartsAt: r.StartsAt, EndsAt: r.EndsAt, Active: r.Active}
	}
	slices.SortStableFunc(out, func(a, b mealPeriodSnapshot) int {
		return strings.Compare(a.StartsAt, b.StartsAt)
	})
	return out
}
