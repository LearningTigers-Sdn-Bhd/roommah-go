package commands

import (
	"context"

	"go.laravel.com/console"

	"app/actions/booking"
)

type BookingRefundsSubmit struct{}

func (*BookingRefundsSubmit) Name() string { return "booking:submit-refunds" }

func (*BookingRefundsSubmit) Description() string {
	return "Submit queued direct-booking refunds to Curlec"
}

func (*BookingRefundsSubmit) Run(ctx context.Context, _ *console.Console) error {
	return booking.SubmitQueuedBookingRefunds(ctx)
}
