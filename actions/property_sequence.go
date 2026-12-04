package actions

import (
	"context"
	"fmt"

	"go.laravel.com/db"
)

// nextPropertySequence returns the next document number for a property. It must run inside a transaction:
// the advisory lock serialises concurrent writers until commit, so two requests cannot read the same count.
// table is always a constant from this package, never user input.
func nextPropertySequence(ctx context.Context, table string, propertyID int64) (int64, error) {
	if _, err := db.Exec(ctx, "select pg_advisory_xact_lock(hashtext(?), (?::bigint % 2147483647)::int)", table, propertyID); err != nil {
		return 0, fmt.Errorf("lock %s numbering: %w", table, err)
	}

	count, err := db.SelectOne[int64](ctx, "select count(*) from "+table+" where property_id = ?", propertyID)
	if err != nil {
		return 0, err
	}

	return count + 1, nil
}
