package transport

import (
	"context"

	"go.laravel.com/db"

	"app/models"
)

// Serialize timetable and manifest-changing writes that depend on the absence of a run or a guest.
func lockDispatch(ctx context.Context, propertyID int64, mode models.TransportMode) error {
	_, err := db.Exec(ctx, "select pg_advisory_xact_lock(hashtextextended(?, ?))", "transport:"+string(mode), propertyID)
	return err
}
