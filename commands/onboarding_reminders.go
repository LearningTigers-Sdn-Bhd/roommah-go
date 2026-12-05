package commands

import (
	"context"
	"fmt"

	"go.laravel.com/console"

	"app/actions/onboarding"
)

type OnboardingReminders struct{}

func (*OnboardingReminders) Name() string { return "onboarding:send-reminders" }

func (*OnboardingReminders) Description() string {
	return "Remind property owners when their setup has stalled"
}

func (*OnboardingReminders) Run(ctx context.Context, c *console.Console) error {
	sent, err := onboarding.SendOnboardingReminders(ctx)
	c.Line(fmt.Sprintf("Sent onboarding reminders for %d properties.", sent))
	return err
}
