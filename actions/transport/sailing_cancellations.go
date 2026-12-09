package transport

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/actions/core"
	"app/models"
)

// guestsOnRun counts the guests whose leg is on this stored run on its date.
func guestsOnRun(ctx context.Context, run models.TransportRun) (int, error) {
	return db.SelectOne[int](ctx, `select coalesce(sum(s.adults + s.children), 0) from stay_transport_legs l join stays s on s.id = l.stay_id
		where l.property_id = ? and l.run_id = ? and not s.test_booking and s.status in ('confirmed', 'checked_in', 'checked_out')
			and case when l.direction = 'in' then s.arrival_date else s.departure_date end = ?`, run.PropertyID, run.ID, run.Date)
}

func hasGuests(count int) error {
	if count == 0 {
		return nil
	}
	return refuse("sailing_has_guests", "sailing", fmt.Sprintf("Move the %d guests first.", count))
}

// RemoveSailing deletes an added boat or an extra trip with no guests. The first sailing is reset or cancelled instead.
func RemoveSailing(ctx context.Context, prop *models.Property, actor *models.User, runID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := requireMode(ctx, prop, models.TransportBoat); err != nil {
			return err
		}
		if err := lockDispatch(ctx, prop.ID, models.TransportBoat); err != nil {
			return err
		}
		run, err := lockSailing(ctx, prop.ID, runID)
		if err != nil {
			return err
		}
		if err := openDate(prop, run.Date); err != nil {
			return err
		}
		if run.DepartureID != nil {
			first, err := db.SelectOne[int64](ctx, "select min(id) from transport_runs where departure_id = ? and date = ?", *run.DepartureID, run.Date)
			if err != nil || first == run.ID {
				return orRefuse(err, "main_sailing", "sailing", "Reset this departure to the timetable or cancel the trip instead.")
			}
		}
		count, err := guestsOnRun(ctx, run)
		if err != nil {
			return err
		}
		if err := hasGuests(count); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, "delete from transport_runs where id = ?", run.ID); err != nil {
			return err
		}
		return core.LogActivity(ctx, &prop.ID, actor, "boat_sailing.removed", "boat_sailing", run.ID, map[string]any{"date": run.Date.String()})
	})
}

// ResetDepartureDate deletes a departure's stored sailings of a date. Refused while an added boat or extra trip has guests.
func ResetDepartureDate(ctx context.Context, prop *models.Property, actor *models.User, departureID int64, day date.Date) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := requireMode(ctx, prop, models.TransportBoat); err != nil {
			return err
		}
		if err := openDate(prop, day); err != nil {
			return err
		}
		if err := lockDispatch(ctx, prop.ID, models.TransportBoat); err != nil {
			return err
		}
		dep, err := lockBoatDeparture(ctx, prop.ID, departureID)
		if err != nil {
			return err
		}
		runs, err := db.Select[models.TransportRun](ctx, "select * from transport_runs where departure_id = ? and date = ? order by id", dep.ID, day)
		if err != nil {
			return err
		}
		for i, run := range runs {
			if count, err := guestsOnRun(ctx, run); err != nil || (i > 0 && count > 0) {
				return orRefuse(err, "sailing_has_guests", "sailing", fmt.Sprintf("Move the %d guests off the added boat first.", count))
			}
		}
		if _, err := db.Exec(ctx, "delete from transport_runs where departure_id = ? and date = ?", dep.ID, day); err != nil {
			return err
		}
		return core.LogActivity(ctx, &prop.ID, actor, "boat_sailing.reset", "boat_departure", dep.ID, map[string]any{"date": day.String()})
	})
}

// CancelDepartureDate cancels every boat of a departure on a date, or undoes it. Refused while guests are booked on it.
func CancelDepartureDate(ctx context.Context, prop *models.Property, actor *models.User, departureID int64, day date.Date, cancelled bool) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := requireMode(ctx, prop, models.TransportBoat); err != nil {
			return err
		}
		if err := openDate(prop, day); err != nil {
			return err
		}
		if err := lockDispatch(ctx, prop.ID, models.TransportBoat); err != nil {
			return err
		}
		if _, err := storeMainSailing(ctx, prop.ID, departureID, day); err != nil {
			return err
		}
		if !cancelled {
			archived, err := departureUsesArchivedFleet(ctx, prop.ID, departureID, day)
			if err != nil {
				return err
			}
			if archived {
				return refuse("archived_fleet", "sailing", "Replace archived vehicles and crew before restoring this departure.")
			}
		}
		event := "boat_sailing.restored"
		var at *time.Time
		if cancelled {
			guests, err := db.SelectOne[int](ctx, `select coalesce(sum(s.adults + s.children), 0) from stay_transport_legs l join stays s on s.id = l.stay_id
				where l.property_id = ? and l.departure_id = ? and not s.test_booking and s.status in ('confirmed', 'checked_in', 'checked_out')
					and case when l.direction = 'in' then s.arrival_date else s.departure_date end = ?`, prop.ID, departureID, day)
			if err != nil {
				return err
			}
			if err := hasGuests(guests); err != nil {
				return err
			}
			now := date.Now(ctx)
			at, event = &now, "boat_sailing.cancelled"
		}
		if _, err := db.Exec(ctx, "update transport_runs set cancelled_at = ?, cancelled_by = ?, updated_at = now() where departure_id = ? and date = ?",
			at, tickBy(actor, cancelled), departureID, day); err != nil {
			return err
		}
		return core.LogActivity(ctx, &prop.ID, actor, event, "boat_departure", departureID, map[string]any{"date": day.String()})
	})
}

func departureUsesArchivedFleet(ctx context.Context, propertyID, departureID int64, day date.Date) (bool, error) {
	return db.SelectOne[bool](ctx, `select exists(
		select 1 from transport_runs r
		left join transport_vehicles v on v.property_id = r.property_id and v.id = r.vehicle_id
		where r.property_id = ? and r.departure_id = ? and r.date = ?
			and (v.archived_at is not null or exists (
				select 1 from transport_run_crew rc
				join transport_crew c on c.property_id = rc.property_id and c.id = rc.crew_id
				where rc.property_id = r.property_id and rc.run_id = r.id and c.archived_at is not null
			))
	)`, propertyID, departureID, day)
}
