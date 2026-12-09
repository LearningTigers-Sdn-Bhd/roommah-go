package ledger

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

// FacilityHold is a Tentative booking that overlaps a range. It never blocks; staff see it as a warning.
type FacilityHold struct {
	StartsAt string `json:"starts_at"`
	EndsAt   string `json:"ends_at"`
	Owner    string `json:"owner"`
	EventID  *int64 `json:"-"`
}

// overlappingFacilityBookings are the live bookings of a facility on a date whose time overlaps from–to.
// Times overlap when one starts before the other ends, so 09:00–18:00 and 18:00–23:00 do not.
func overlappingFacilityBookings(ctx context.Context, f models.Facility, day date.Date, from, to string, ignoreID int64) ([]models.FacilityBooking, error) {
	return db.Select[models.FacilityBooking](ctx, `
		select * from facility_bookings
		where property_id = ? and facility_id = ? and booking_date = ? and status <> 'cancelled'
			and starts_at < ? and ends_at > ? and id <> ?
		order by starts_at, id`, f.PropertyID, f.ID, day, to, from, ignoreID)
}

// facilityPeak is the most the Confirmed bookings take at one moment inside from–to. A private booking takes the
// whole capacity. The load only rises when a booking starts, so the range start and each start inside it suffice.
func facilityPeak(f models.Facility, bookings []models.FacilityBooking, from, to string) int {
	moments := []string{from}
	for _, b := range bookings {
		if b.StartsAt > from && b.StartsAt < to {
			moments = append(moments, b.StartsAt)
		}
	}
	peak := 0
	for _, m := range moments {
		load := 0
		for _, b := range bookings {
			if b.Status == models.FacilityBookingConfirmed && b.StartsAt <= m && b.EndsAt > m {
				load += facilityLoad(f, b.Quantity, b.Private)
			}
		}
		peak = max(peak, load)
	}
	return peak
}

func facilityLoad(f models.Facility, quantity int, private bool) int {
	if private {
		return max(quantity, f.Capacity)
	}
	return quantity
}

// facilityFits says whether a Confirmed booking of quantity fits at every moment of from–to.
func facilityFits(ctx context.Context, f models.Facility, day date.Date, from, to string, quantity int, private bool, ignoreID int64) (bool, error) {
	bookings, err := overlappingFacilityBookings(ctx, f, day, from, to, ignoreID)
	if err != nil {
		return false, err
	}
	return facilityPeak(f, bookings, from, to)+facilityLoad(f, quantity, private) <= f.Capacity, nil
}

// FacilityPlacesLeft is the capacity less the most Confirmed bookings take at any moment of from–to, never below 0.
func FacilityPlacesLeft(ctx context.Context, f models.Facility, day date.Date, from, to string) (int, error) {
	bookings, err := overlappingFacilityBookings(ctx, f, day, from, to, 0)
	if err != nil {
		return 0, err
	}
	return max(0, f.Capacity-facilityPeak(f, bookings, from, to)), nil
}

// facilityTentativeHolds are the Tentative bookings of other owners that overlap from–to.
func facilityTentativeHolds(ctx context.Context, f models.Facility, day date.Date, from, to string, ignoreID int64, exceptEventID *int64) ([]FacilityHold, error) {
	return db.Select[FacilityHold](ctx, `
		select b.starts_at, b.ends_at, coalesce(e.name, 'Reservation') as owner, b.event_id
		from facility_bookings b left join events e on e.id = b.event_id and e.property_id = b.property_id
		where b.property_id = ? and b.facility_id = ? and b.booking_date = ? and b.status = 'tentative'
			and b.starts_at < ? and b.ends_at > ? and b.id <> ? and (?::bigint is null or b.event_id is distinct from ?::bigint)
		order by b.starts_at, b.id`, f.PropertyID, f.ID, day, to, from, ignoreID, exceptEventID, exceptEventID)
}
