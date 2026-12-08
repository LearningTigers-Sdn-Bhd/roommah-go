package commands

import (
	"context"

	"go.laravel.com/console"
	"go.laravel.com/queue"

	"app/jobs"
)

type AgentPaymentReminders struct{}

func (*AgentPaymentReminders) Name() string { return "agent-payments:send-reminders" }

func (*AgentPaymentReminders) Description() string {
	return "Queue agent payment reminders for open bookings"
}

func (*AgentPaymentReminders) Run(ctx context.Context, c *console.Console) error {
	if _, err := queue.Dispatch(ctx, jobs.SendAgentPaymentReminders{}); err != nil {
		return err
	}
	c.Line("Queued agent payment reminders.")
	return nil
}
