package commands

import (
	"context"

	"go.laravel.com/console"

	"app/actions/booking"
)

type BookingHoldsExpire struct{}

func (*BookingHoldsExpire) Name() string { return "booking:expire-holds" }

func (*BookingHoldsExpire) Description() string { return "Release expired online booking holds" }

func (*BookingHoldsExpire) Run(ctx context.Context, _ *console.Console) error {
	return booking.ExpireBookingHolds(ctx)
}
