package actions

import (
	"context"
	"fmt"

	"go.laravel.com/db"
)

// nextPropertySequence returns the next sequential document number for a property and kind.
// It must run inside a transaction: the advisory lock serialises concurrent writers until commit,
// and document_sequences keeps numbers monotonic even when rows are voided or filtered.
func nextPropertySequence(ctx context.Context, kind string, propertyID int64) (int64, error) {
	if _, err := db.Exec(ctx, "select pg_advisory_xact_lock(hashtext(?), (?::bigint % 2147483647)::int)", kind, propertyID); err != nil {
		return 0, fmt.Errorf("lock %s numbering: %w", kind, err)
	}

	current, err := db.SelectOne[int64](
		ctx,
		"select last_number from document_sequences where property_id = ? and doc_type = ?",
		propertyID, kind,
	)
	if err == nil {
		next := current + 1
		if _, err := db.Exec(ctx, `
			update document_sequences
			set last_number = ?, updated_at = now()
			where property_id = ? and doc_type = ?
		`, next, propertyID, kind); err != nil {
			return 0, err
		}
		return next, nil
	}
	if !db.IsNotFound(err) {
		return 0, err
	}

	floor, err := initialSequenceFloor(ctx, kind, propertyID)
	if err != nil {
		return 0, err
	}
	next := floor + 1
	if _, err := db.Exec(ctx, `
		insert into document_sequences (property_id, doc_type, last_number, created_at, updated_at)
		values (?, ?, ?, now(), now())
	`, propertyID, kind, next); err != nil {
		return 0, err
	}
	return next, nil
}

func initialSequenceFloor(ctx context.Context, kind string, propertyID int64) (int64, error) {
	switch kind {
	case "stays":
		return db.SelectOne[int64](ctx, "select count(*) from stays where property_id = ?", propertyID)
	case "folios":
		return db.SelectOne[int64](ctx, "select count(*) from folios where property_id = ?", propertyID)
	case "payments":
		return db.SelectOne[int64](ctx, "select count(*) from payments where property_id = ?", propertyID)
	default:
		return 0, nil
	}
}
