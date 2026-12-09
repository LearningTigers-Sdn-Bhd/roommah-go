package commands

import (
	"context"

	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/db"
)

type PruneAPIIdempotency struct{}

func (*PruneAPIIdempotency) Name() string        { return "api-idempotency:prune" }
func (*PruneAPIIdempotency) Description() string { return "Prune expired API write responses" }
func (*PruneAPIIdempotency) Run(ctx context.Context, _ *console.Console) error {
	_, err := db.Exec(ctx, "delete from api_idempotency_keys where expires_at <= ?", date.Now(ctx))
	return err
}
