package jobs

import (
	"context"

	"app/actions/ledger"
)

type SendAgentPaymentReminders struct{}

func (SendAgentPaymentReminders) Handle(ctx context.Context) error {
	_, err := ledger.SendAgentPaymentReminders(ctx)
	return err
}
