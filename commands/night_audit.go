package commands

import (
	"context"
	"fmt"

	"go.laravel.com/console"

	"app/actions/ledger"
)

type NightAudit struct{}

func (*NightAudit) Name() string { return "night-audit:run" }
func (*NightAudit) Description() string {
	return "Run automatic nightly posting and close the business date for active properties"
}

func (*NightAudit) Run(ctx context.Context, c *console.Console) error {
	count, err := ledger.RunScheduledNightAudits(ctx)
	if err != nil {
		return err
	}
	c.Line(fmt.Sprintf("Completed night audit for %d properties.", count))
	return nil
}
