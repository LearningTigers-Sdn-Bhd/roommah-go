package booking

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

const BookingHoldGuestDetailsRetentionDays = 30

// PurgeBookingHoldGuestDetails clears guest details and IP digests on expired or confirmed holds
// older than 30 days. Active held holds keep their guest details until confirmed or expired.
func PurgeBookingHoldGuestDetails(ctx context.Context) (int64, error) {
	cutoff := date.Now(ctx).AddDate(0, 0, -BookingHoldGuestDetailsRetentionDays)
	res, err := db.Exec(ctx, `
		update booking_holds
		set guest_details = null, guest_ip_digest = null
		where status in ('expired', 'confirmed')
		  and updated_at <= ?
		  and (guest_details is not null or guest_ip_digest is not null)
	`, cutoff)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return n, nil
}
