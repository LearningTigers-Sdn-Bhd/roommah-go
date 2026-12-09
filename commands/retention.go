package commands

import (
	"context"
	"fmt"

	"go.laravel.com/console"

	"app/actions/booking"
	"app/actions/core"
	"app/actions/ledger"
)

type PurgeExpiredIdentityScans struct{}

func (*PurgeExpiredIdentityScans) Name() string { return "guests:purge-expired-scans" }
func (*PurgeExpiredIdentityScans) Description() string {
	return "Delete expired guest identity scan files past each property's retention window"
}
func (*PurgeExpiredIdentityScans) Run(ctx context.Context, out *console.Console) error {
	deleted, err := ledger.PurgeExpiredIdentityScans(ctx)
	if deleted > 0 && out != nil {
		out.Infof("Purged %d expired guest identity scan file(s).", deleted)
	}
	return err
}

type PruneMailLogs struct{}

func (*PruneMailLogs) Name() string        { return "notifications:prune-mail-logs" }
func (*PruneMailLogs) Description() string { return "Prune mail log rows older than 90 days" }
func (*PruneMailLogs) Run(ctx context.Context, out *console.Console) error {
	deleted, err := core.PruneMailLogs(ctx)
	if err != nil {
		return err
	}
	if deleted > 0 && out != nil {
		out.Info(fmt.Sprintf("Pruned %d mail log row(s).", deleted))
	}
	return nil
}

type PruneNotifications struct{}

func (*PruneNotifications) Name() string { return "notifications:prune" }
func (*PruneNotifications) Description() string {
	return "Prune read staff notifications after 90 days and all staff notifications after 365 days"
}
func (*PruneNotifications) Run(ctx context.Context, out *console.Console) error {
	deleted, err := core.PruneStaffNotifications(ctx)
	if err != nil {
		return err
	}
	if deleted > 0 && out != nil {
		out.Info(fmt.Sprintf("Pruned %d staff notification(s).", deleted))
	}
	return nil
}

type PurgeBookingHoldGuestDetails struct{}

func (*PurgeBookingHoldGuestDetails) Name() string { return "booking:purge-hold-guest-details" }
func (*PurgeBookingHoldGuestDetails) Description() string {
	return "Clear guest details on expired or confirmed booking holds older than 30 days"
}
func (*PurgeBookingHoldGuestDetails) Run(ctx context.Context, out *console.Console) error {
	cleared, err := booking.PurgeBookingHoldGuestDetails(ctx)
	if err != nil {
		return err
	}
	if cleared > 0 && out != nil {
		out.Info(fmt.Sprintf("Cleared guest details on %d booking hold(s).", cleared))
	}
	return nil
}
