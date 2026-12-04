package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func expandGuestsAndIdentityDocuments(ctx context.Context) error {
	if err := alterGuestsTable(ctx); err != nil {
		return err
	}
	if err := createGuestNotesTable(ctx); err != nil {
		return err
	}

	return createGuestIdentityDocumentsTable(ctx)
}

func alterGuestsTable(ctx context.Context) error {
	return schema.Alter(ctx, "guests", func(table *schema.Blueprint) {
		table.String("name_key").Length(200).Nullable()
		table.Char("nationality_code").Length(2).Nullable()
		table.Date("date_of_birth").Nullable()
		table.String("gender").Length(16).Nullable()
		table.String("address_line1").Length(200).Nullable()
		table.String("city").Length(100).Nullable()
		table.Char("country_code").Length(2).Nullable()
		table.Boolean("is_vip").Default(false)
		table.Timestamp("blacklisted_at").Nullable()
		table.String("blacklist_reason").Length(500).Nullable()
		table.Timestamp("anonymized_at").Nullable()

		table.Check("guests_gender_check", "gender is null or gender in ('male', 'female')")
		table.Check("guests_blacklist_reason_check", "blacklisted_at is null or (blacklist_reason is not null and btrim(blacklist_reason) <> '')")
	})
}

func createGuestNotesTable(ctx context.Context) error {
	return schema.Create(ctx, "guest_notes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Constrained().CascadeOnDelete()
		table.ForeignID("guest_id").Constrained().CascadeOnDelete()
		table.ForeignID("author_id").Nullable().References("users").NullOnDelete()
		table.Text("body")
		table.Timestamp("created_at").UseCurrent()

		table.Index("guest_id", "created_at")
	})
}

func createGuestIdentityDocumentsTable(ctx context.Context) error {
	return schema.Create(ctx, "guest_identity_documents", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Constrained().CascadeOnDelete()
		table.ForeignID("guest_id").Constrained().CascadeOnDelete()
		table.String("doc_type").Length(20)
		table.Text("number_encrypted")
		table.Char("number_blind_index").Length(64)
		table.String("number_last4").Length(8)
		table.Char("issuing_country_code").Length(2).Nullable()
		table.Date("expires_on").Nullable()
		table.Text("front_scan_path").Nullable()
		table.String("front_scan_mime").Length(80).Nullable()
		table.Text("back_scan_path").Nullable()
		table.String("back_scan_mime").Length(80).Nullable()
		table.Timestamps()

		table.Index("property_id", "number_blind_index")
		table.Index("guest_id")
		table.Check("guest_id_docs_type_check", "doc_type in ('mykad', 'passport', 'other')")
	})
}
