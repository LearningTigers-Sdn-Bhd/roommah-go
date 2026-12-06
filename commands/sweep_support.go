package commands

import (
	"context"

	"go.laravel.com/console"

	"app/actions/platform"
)

type SweepSupport struct{}

func (*SweepSupport) Name() string { return "support:sweep" }
func (*SweepSupport) Description() string {
	return "End expired support sessions and notify property owners"
}
func (*SweepSupport) Run(ctx context.Context, _ *console.Console) error {
	return platform.SweepSupportSessions(ctx)
}
