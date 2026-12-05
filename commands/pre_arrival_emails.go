package commands

import (
	"context"
	"fmt"

	"go.laravel.com/console"

	"app/actions/ledger"
)

type PreArrivalEmails struct{}

func (*PreArrivalEmails) Name() string { return "stays:send-pre-arrival" }

func (*PreArrivalEmails) Description() string {
	return "Queue pre-arrival reminder emails for confirmed stays arriving tomorrow"
}

func (*PreArrivalEmails) Run(ctx context.Context, c *console.Console) error {
	queued, err := ledger.QueuePreArrivalEmails(ctx)
	if err != nil {
		return err
	}
	c.Line(fmt.Sprintf("Queued %d pre-arrival email(s).", queued))
	return nil
}
