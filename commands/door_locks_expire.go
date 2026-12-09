package commands

import (
	"context"
	"fmt"

	"go.laravel.com/console"

	"app/actions/doorlocks"
)

type DoorLocksExpire struct{}

func (*DoorLocksExpire) Name() string { return "door-locks:expire" }

func (*DoorLocksExpire) Description() string {
	return "Expire past-end TTLock passcodes and clean them from gateway locks"
}

func (*DoorLocksExpire) Run(ctx context.Context, c *console.Console) error {
	n, err := doorlocks.ExpireDoorPasscodes(ctx)
	if err != nil {
		return err
	}
	swept, err := doorlocks.SweepAllKeyportJobs(ctx)
	if err != nil {
		return err
	}
	c.Line(fmt.Sprintf("Expired %d door passcode(s) and swept %d key card job(s).", n, swept))
	return nil
}
