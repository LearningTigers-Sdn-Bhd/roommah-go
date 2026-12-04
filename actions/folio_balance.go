package actions

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/numeric"
)

func FolioBalance(ctx context.Context, folioID int64) (numeric.Decimal, error) {
	sum, err := db.SelectOne[numeric.Decimal](
		ctx,
		"select coalesce(sum(amount), 0.00) from folio_lines where folio_id = ?",
		folioID,
	)
	if err != nil {
		return numeric.Decimal{}, fmt.Errorf("calculate folio balance: %w", err)
	}

	return sum.Round(2), nil
}
