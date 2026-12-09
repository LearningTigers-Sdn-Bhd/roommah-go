package operations

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/feature"

	"app/features"
	"app/models"
)

type CalendarFacilityRow struct {
	ID       int64                   `json:"id"`
	Name     string                  `json:"name"`
	Kind     models.FacilityKind     `json:"kind"`
	BookedBy models.FacilityBookedBy `json:"bookedBy"`
	Capacity int                     `json:"capacity"`
	Single   bool                    `json:"single"`
	Active   bool                    `json:"active"`
}

type CalendarFacilityCell struct {
	FacilityID int64  `json:"facilityId"`
	Date       string `json:"date"`
	Booked     int    `json:"booked"`
	Full       bool   `json:"full"`
	Bookings   int    `json:"bookings"`
	Tentative  int    `json:"tentative"`
}

// BuildFacilityTimeline returns facility rows and day cells for [start, end) when the Facilities feature is on.
// When the feature is off, rows is nil and cells is empty. Uses two constant queries regardless of booking count.
func BuildFacilityTimeline(ctx context.Context, prop *models.Property, start, end date.Date) ([]CalendarFacilityRow, []CalendarFacilityCell, error) {
	if on, err := feature.For(prop).Active(ctx, features.Facilities); err != nil || !on {
		return nil, []CalendarFacilityCell{}, err
	}
	lastDay := end.AddDays(-1)
	facilities, err := db.Select[models.Facility](ctx, `
		select * from facilities f
		where f.property_id = ? and (f.active or exists (
			select 1 from facility_bookings b
			where b.property_id = f.property_id and b.facility_id = f.id
				and b.status <> 'cancelled' and b.booking_date between ? and ?
		))
		order by f.position, f.id`, prop.ID, start, lastDay)
	if err != nil {
		return nil, nil, err
	}
	bookings, err := db.Select[models.FacilityBooking](ctx, `
		select * from facility_bookings
		where property_id = ? and status <> 'cancelled' and booking_date between ? and ?
		order by facility_id, booking_date, starts_at, id`, prop.ID, start, lastDay)
	if err != nil {
		return nil, nil, err
	}

	rows := make([]CalendarFacilityRow, len(facilities))
	byID := make(map[int64]models.Facility, len(facilities))
	for i, f := range facilities {
		byID[f.ID] = f
		rows[i] = CalendarFacilityRow{
			ID: f.ID, Name: f.Name, Kind: f.Kind, BookedBy: f.BookedBy,
			Capacity: f.Capacity, Single: f.Capacity == 1 && f.BookedBy == models.FacilityByItem, Active: f.Active,
		}
	}
	return rows, buildFacilityCells(byID, bookings), nil
}

func buildFacilityCells(facilities map[int64]models.Facility, bookings []models.FacilityBooking) []CalendarFacilityCell {
	type cellKey struct {
		facilityID int64
		day        date.Date
	}
	order := []cellKey{}
	grouped := map[cellKey][]models.FacilityBooking{}
	for _, b := range bookings {
		k := cellKey{b.FacilityID, b.BookingDate}
		if _, seen := grouped[k]; !seen {
			order = append(order, k)
		}
		grouped[k] = append(grouped[k], b)
	}
	cells := make([]CalendarFacilityCell, 0, len(order))
	for _, k := range order {
		f, ok := facilities[k.facilityID]
		if !ok {
			continue
		}
		dayBookings := grouped[k]
		booked := dayPeakConfirmed(f, dayBookings)
		tentative := 0
		for _, b := range dayBookings {
			if b.Status == models.FacilityBookingTentative {
				tentative++
			}
		}
		cells = append(cells, CalendarFacilityCell{
			FacilityID: k.facilityID, Date: k.day.String(), Booked: booked,
			Full: booked >= f.Capacity, Bookings: len(dayBookings), Tentative: tentative,
		})
	}
	return cells
}

func dayPeakConfirmed(f models.Facility, bookings []models.FacilityBooking) int {
	peak := 0
	for _, b := range bookings {
		if b.Status != models.FacilityBookingConfirmed {
			continue
		}
		load := 0
		for _, other := range bookings {
			if other.Status == models.FacilityBookingConfirmed && other.StartsAt <= b.StartsAt && other.EndsAt > b.StartsAt {
				if other.Private {
					load += max(other.Quantity, f.Capacity)
				} else {
					load += other.Quantity
				}
			}
		}
		peak = max(peak, load)
	}
	return peak
}
