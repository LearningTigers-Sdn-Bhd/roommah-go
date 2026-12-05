package commands

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/console"
	"go.laravel.com/db"

	"app/actions/commissions"
)

type RecordCommissions struct{}

func (*RecordCommissions) Name() string { return "commissions:record" }

func (*RecordCommissions) Description() string { return "Record commissions and settled booking money" }

func (*RecordCommissions) Run(ctx context.Context, _ *console.Console) error {
	return eachCommissionProperty(ctx, commissions.RecordDue)
}

type GeneratePayoutVouchers struct{}

func (*GeneratePayoutVouchers) Name() string { return "commissions:vouchers" }

func (*GeneratePayoutVouchers) Description() string {
	return "Generate vouchers for the latest commission cutoff"
}

func (*GeneratePayoutVouchers) Run(ctx context.Context, _ *console.Console) error {
	cutoff := commissions.CurrentCycle(ctx)
	return eachCommissionProperty(ctx, func(ctx context.Context, id int64) error {
		return commissions.GenerateVoucher(ctx, id, cutoff)
	})
}

func eachCommissionProperty(ctx context.Context, action func(context.Context, int64) error) error {
	ids, err := db.Select[int64](ctx, "select id from properties order by id")
	if err != nil {
		return err
	}
	var failed error
	for _, id := range ids {
		if err := action(ctx, id); err != nil {
			failed = errors.Join(failed, fmt.Errorf("property %d: %w", id, err))
		}
	}
	return failed
}
