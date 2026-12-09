package ledger

import (
	"context"

	"go.laravel.com/db"
)

func RepointGuestAIContactsTx(ctx context.Context, propertyID, survivorID, duplicateID int64) (int64, error) {
	result, err := db.Exec(ctx, "update ai_contacts set guest_id = ? where property_id = ? and guest_id = ?", survivorID, propertyID, duplicateID)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
