package transport

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/actions/core"
	"app/models"
)

func lockLeg(ctx context.Context, prop *models.Property, legID int64) (models.StayTransportLeg, error) {
	leg, err := db.SelectOne[models.StayTransportLeg](ctx, "select * from stay_transport_legs where property_id = ? and id = ?", prop.ID, legID)
	if db.IsNotFound(err) {
		return leg, ErrNotFound
	}
	if err != nil {
		return leg, err
	}
	if err := requireMode(ctx, prop, leg.Mode); err != nil {
		return leg, err
	}
	if _, err := lockStay(ctx, prop.ID, leg.StayID); err != nil {
		return leg, err
	}
	return db.SelectOne[models.StayTransportLeg](ctx, "select * from stay_transport_legs where id = ?", legID)
}

func legEvent(mode models.TransportMode, suffix string) string {
	if mode == models.TransportBoat {
		return "reservation.boat_trip_" + suffix
	}
	return "reservation.transfer_" + suffix
}

// SetLegTicks marks legs as arrived (in) or left (out), or undoes it. It records who and when and never checks anyone in or out.
func SetLegTicks(ctx context.Context, prop *models.Property, actor *models.User, legIDs []int64, ticked bool) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		for _, id := range uniqueIDs(legIDs) {
			leg, err := lockLeg(ctx, prop, id)
			if err != nil {
				return err
			}
			if (leg.TickedAt != nil) == ticked {
				continue
			}
			var at *time.Time
			if ticked {
				now := date.Now(ctx)
				at = &now
			}
			if _, err := db.Exec(ctx, "update stay_transport_legs set ticked_at = ?, ticked_by = ?, updated_at = now() where id = ?", at, tickBy(actor, ticked), leg.ID); err != nil {
				return err
			}
			suffix := "ticked"
			if !ticked {
				suffix = "unticked"
			}
			if err := core.LogActivity(ctx, &prop.ID, actor, legEvent(leg.Mode, suffix), "stay", leg.StayID, map[string]any{"direction": leg.Direction}); err != nil {
				return err
			}
		}
		return nil
	})
}

func tickBy(actor *models.User, ticked bool) *int64 {
	if !ticked {
		return nil
	}
	return actorID(actor)
}

// SetLegNote saves a leg's note and keeps its tick. An unchanged note logs nothing.
func SetLegNote(ctx context.Context, prop *models.Property, actor *models.User, legID int64, note *string) error {
	value, ok := trimmed(note, 255)
	if !ok {
		return refuse("note", "note", "Enter a note of at most 255 characters.")
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		leg, err := lockLeg(ctx, prop, legID)
		if err != nil || deref(leg.Note) == deref(value) {
			return err
		}
		if _, err := db.Exec(ctx, "update stay_transport_legs set note = ?, updated_at = now() where id = ?", value, leg.ID); err != nil {
			return err
		}
		return core.LogActivity(ctx, &prop.ID, actor, legEvent(leg.Mode, "note_set"), "stay", leg.StayID, map[string]any{"direction": leg.Direction})
	})
}
