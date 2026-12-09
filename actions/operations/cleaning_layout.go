package operations

import (
	"context"
	"errors"
	"slices"
	"strings"

	"go.laravel.com/db"

	"app/actions/core"
	"app/models"
)

var ErrCleaningColumns = errors.New("Choose each column at most once and include Unit and Status.")

var CleaningColumns = []models.EnumOption{
	{Value: "unit", Label: "Unit"},
	{Value: "status", Label: "Status"},
	{Value: "schedule", Label: "Schedule"},
	{Value: "cleaner", Label: "Cleaner"},
	{Value: "remark", Label: "Notes"},
}

type CleaningLayout struct {
	Columns   []string `json:"columns"`
	Landscape bool     `json:"landscape"`
}

func LoadCleaningLayout(ctx context.Context, propertyID int64) (CleaningLayout, error) {
	type storedLayout struct {
		Columns   string
		Landscape bool
	}
	row, err := db.SelectOne[storedLayout](ctx, "select array_to_string(columns, ',') as columns, landscape from cleaning_layouts where property_id = ?", propertyID)
	if db.IsNotFound(err) {
		keys := make([]string, 0, len(CleaningColumns))
		for _, column := range CleaningColumns {
			keys = append(keys, column.Value)
		}
		return CleaningLayout{Columns: keys, Landscape: true}, nil
	}
	return CleaningLayout{Columns: strings.Split(row.Columns, ","), Landscape: row.Landscape}, err
}

func SaveCleaningLayout(ctx context.Context, propertyID int64, actor *models.User, layout CleaningLayout) error {
	if !slices.Contains(layout.Columns, "unit") || !slices.Contains(layout.Columns, "status") || len(layout.Columns) > len(CleaningColumns) {
		return ErrCleaningColumns
	}
	seen := make(map[string]bool, len(layout.Columns))
	for _, key := range layout.Columns {
		if seen[key] || !slices.ContainsFunc(CleaningColumns, func(c models.EnumOption) bool { return c.Value == key }) {
			return ErrCleaningColumns
		}
		seen[key] = true
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, `insert into cleaning_layouts(property_id, columns, landscape) values (?, ?, ?)
			on conflict(property_id) do update set columns = excluded.columns, landscape = excluded.landscape`,
			propertyID, layout.Columns, layout.Landscape); err != nil {
			return err
		}
		return core.LogActivity(ctx, &propertyID, actor, "cleaning.layout_saved", "property", propertyID,
			map[string]any{"columns": layout.Columns, "landscape": layout.Landscape})
	})
}
