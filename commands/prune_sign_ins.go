package commands

import (
	"context"

	"go.laravel.com/console"

	"app/actions/platform"
)

type PruneSignIns struct{}

func (*PruneSignIns) Name() string        { return "sign-ins:prune" }
func (*PruneSignIns) Description() string { return "Prune sign-in events older than 90 days" }
func (*PruneSignIns) Run(ctx context.Context, _ *console.Console) error {
	return platform.PruneSignIns(ctx)
}
