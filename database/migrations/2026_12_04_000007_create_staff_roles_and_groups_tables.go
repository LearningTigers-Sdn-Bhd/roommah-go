package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createStaffRolesAndGroupsTables(ctx context.Context) error {
	if err := createPropertyGroupsTable(ctx); err != nil {
		return err
	}
	if err := createRolesTables(ctx); err != nil {
		return err
	}
	if err := createPropertyMembershipsTable(ctx); err != nil {
		return err
	}

	return createStaffInvitationsTable(ctx)
}

func createPropertyGroupsTable(ctx context.Context) error {
	err := schema.Create(ctx, "property_groups", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Length(120)
		table.Timestamps()
	})
	if err != nil {
		return err
	}
	if _, err := db.Exec(ctx, "create unique index property_groups_name_lower_unique on property_groups (lower(name))"); err != nil {
		return err
	}

	return schema.Alter(ctx, "properties", func(table *schema.Blueprint) {
		table.ForeignID("property_group_id").Nullable().Constrained().NullOnDelete()
	})
}

func createRolesTables(ctx context.Context) error {
	err := schema.Create(ctx, "roles", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Constrained().CascadeOnDelete()
		table.String("name").Length(80)
		table.String("default_role").Length(32).Nullable()
		table.Timestamps()

		table.Unique("property_id", "name")
		table.Check("roles_default_role_check", "default_role is null or default_role in ('owner', 'manager', 'operations', 'cleaning', 'finance')")
	})
	if err != nil {
		return err
	}
	if _, err := db.Exec(ctx, "create unique index roles_property_default_role_unique on roles (property_id, default_role) where default_role is not null"); err != nil {
		return err
	}

	return schema.Create(ctx, "role_permissions", func(table *schema.Blueprint) {
		table.ForeignID("role_id").Constrained().CascadeOnDelete()
		table.String("permission").Length(64)

		table.Primary("role_id", "permission")
	})
}

func createPropertyMembershipsTable(ctx context.Context) error {
	return schema.Create(ctx, "property_memberships", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("role_id").Constrained().RestrictOnDelete()
		table.Timestamp("deactivated_at").Nullable()
		table.Timestamps()

		table.Unique("property_id", "user_id")
		table.Index("user_id", "deactivated_at")
	})
}

func createStaffInvitationsTable(ctx context.Context) error {
	err := schema.Create(ctx, "staff_invitations", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Constrained().CascadeOnDelete()
		table.String("email")
		table.ForeignID("role_id").Constrained().RestrictOnDelete()
		table.Char("token_hash").Length(64).Unique()
		table.Timestamp("expires_at")
		table.Timestamp("last_sent_at")
		table.Timestamp("accepted_at").Nullable()
		table.Timestamp("revoked_at").Nullable()
		table.ForeignID("invited_by").Nullable().References("users").NullOnDelete()
		table.Timestamps()

		table.Check("staff_invitations_email_lower_check", "email = lower(email)")
		table.Check("staff_invitations_state_check", "not (accepted_at is not null and revoked_at is not null)")
	})
	if err != nil {
		return err
	}

	_, err = db.Exec(ctx, "create unique index staff_invitations_open_unique on staff_invitations (property_id, email) where accepted_at is null and revoked_at is null")
	return err
}
