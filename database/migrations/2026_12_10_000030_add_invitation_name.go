package migrations

import (
	"context"

	"go.laravel.com/db"
)

// An admin who creates a property for an owner can name them, so the email and the accept page greet them.
func addInvitationName(ctx context.Context) error {
	_, err := db.Exec(ctx, `alter table staff_invitations add column name varchar(200)`)
	return err
}
