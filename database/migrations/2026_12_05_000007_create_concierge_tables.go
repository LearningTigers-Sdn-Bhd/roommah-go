package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createConciergeTables(ctx context.Context) error {
	if err := schema.Create(ctx, "property_concierge_settings", func(t *schema.Blueprint) {
		t.ID()
		t.ForeignID("property_id").Unique().Constrained().CascadeOnDelete()
		t.Text("welcome_message").Nullable()
		t.Text("arrival_instructions").Nullable()
		t.Text("departure_instructions").Nullable()
		t.Text("house_rules").Nullable()
		t.String("emergency_contact").Length(200).Nullable()
		t.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "property_wifi_networks", func(t *schema.Blueprint) {
		t.ID()
		t.ForeignID("property_id").Constrained().CascadeOnDelete()
		t.String("ssid").Length(100)
		t.Text("password_encrypted").Nullable()
		t.String("note").Length(255).Nullable()
		t.Boolean("is_main").Default(false)
		t.Boolean("is_active").Default(true)
		t.Timestamps()
		t.Index("property_id", "is_active")
	})
}
