package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPropertiesTable(ctx context.Context) error {
	err := schema.Create(ctx, "properties", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Length(12).Unique()
		table.String("name")
		table.Char("currency").Length(3).Default("MYR")
		table.Date("business_date")
		table.Timestamps()

		table.Check("properties_code_format", "code ~ '^[A-Z]{2}[0-9]{4,}$'")
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.ForeignID("property_id").Nullable().Constrained().NullOnDelete()
	})
}
