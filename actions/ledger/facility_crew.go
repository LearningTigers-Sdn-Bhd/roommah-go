package ledger

import (
	"context"
	"database/sql"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/actions/core"
	"app/models"
)

var (
	ErrCrewNameTaken = facilityRefusal("crew_name_taken", "Another guide or boat of this property already has this name.")
	ErrCrewInUse     = facilityRefusal("crew_in_use", "A session from today on uses it. Pick someone else for that session first.")
	ErrGuideNotFound = facilityRefusal("guide_not_found", "That guide is not available. Pick another.")
	ErrBoatNotFound  = facilityRefusal("boat_not_found", "That boat is not available. Pick another.")
	ErrNoSlot        = facilityRefusal("no_slot", "This session is no longer on the run sheet. Reload the page.")
)

// CrewInput saves one guide (Phone) or boat (Seats).
type CrewInput struct {
	Name   string
	Phone  *string
	Seats  *int
	Active bool
}

// SaveFacilityCrew creates (id 0) or updates a guide or boat. table is facility_guides or facility_boats.
func SaveFacilityCrew(ctx context.Context, prop *models.Property, actor *models.User, table string, id int64, input CrewInput) (int64, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return 0, facilityRefusal("crew_invalid", "Enter a name.")
	}
	extra, value := "phone", any(core.TrimOptional(input.Phone))
	if table == "facility_boats" {
		extra, value = "seats", input.Seats
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (int64, error) {
		var err error
		if id == 0 {
			id, err = db.SelectOne[int64](ctx, "insert into "+table+" (property_id, name, "+extra+", active) values (?, ?, ?, ?) returning id", prop.ID, name, value, input.Active)
		} else {
			var res sql.Result
			res, err = db.Exec(ctx, "update "+table+" set name = ?, "+extra+" = ?, active = ?, updated_at = now() where property_id = ? and id = ? and deleted_at is null",
				name, value, input.Active, prop.ID, id)
			if n, _ := rowsAffected(res); err == nil && n == 0 {
				err = sql.ErrNoRows
			}
		}
		if db.IsUniqueViolation(err) {
			return 0, ErrCrewNameTaken
		}
		if err != nil {
			return 0, err
		}
		return id, core.LogActivity(ctx, new(prop.ID), actor, crewLogName(table)+".saved", crewLogName(table), id, map[string]any{"name": name, "active": input.Active})
	})
}

// DeleteFacilityCrew turns off and soft deletes a guide or boat no session from the business date on uses.
func DeleteFacilityCrew(ctx context.Context, prop *models.Property, actor *models.User, table string, id int64) error {
	column := "facility_guide_id"
	if table == "facility_boats" {
		column = "facility_boat_id"
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		used, err := db.SelectOne[bool](ctx, "select exists(select 1 from facility_slot_crews where property_id = ? and "+column+" = ? and slot_date >= ?)", prop.ID, id, prop.BusinessDate)
		if err != nil || used {
			return firstErr(err, ErrCrewInUse)
		}
		res, err := db.Exec(ctx, "update "+table+" set active = false, deleted_at = now(), updated_at = now() where property_id = ? and id = ? and deleted_at is null", prop.ID, id)
		if n, _ := rowsAffected(res); err == nil && n == 0 {
			err = sql.ErrNoRows
		}
		if err != nil {
			return err
		}
		return core.LogActivity(ctx, new(prop.ID), actor, crewLogName(table)+".deleted", crewLogName(table), id, nil)
	})
}

func crewLogName(table string) string {
	if table == "facility_boats" {
		return "facility_boat"
	}
	return "facility_guide"
}

func rowsAffected(res sql.Result) (int64, error) {
	if res == nil {
		return 0, nil
	}
	return res.RowsAffected()
}

// SlotCrewInput picks the guide and boat of one activity slot. Nil is Not set.
type SlotCrewInput struct {
	Date     date.Date
	StartsAt string
	EndsAt   string
	GuideID  *int64
	BoatID   *int64
}

// AssignFacilitySlotCrew sets the guide and boat of a slot. A slot must be a session of the activity or the time of a
// live booking on that date. Not set for both deletes the row; a pick that changes nothing writes nothing.
func AssignFacilitySlotCrew(ctx context.Context, prop *models.Property, actor *models.User, facilityID int64, input SlotCrewInput) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		f, err := lockFacility(ctx, prop.ID, facilityID)
		if err != nil {
			return err
		}
		if ok, err := activitySlotExists(ctx, f, input); err != nil || !ok {
			return firstErr(err, ErrNoSlot)
		}
		current, err := db.SelectOne[models.FacilitySlotCrew](ctx, `select * from facility_slot_crews where facility_id = ? and slot_date = ? and starts_at = ? and ends_at = ? for update`,
			f.ID, input.Date, input.StartsAt, input.EndsAt)
		if err != nil && !db.IsNotFound(err) {
			return err
		}
		if sameID(current.FacilityGuideID, input.GuideID) && sameID(current.FacilityBoatID, input.BoatID) {
			return nil
		}
		if err := requireCrewPick(ctx, prop.ID, "facility_guides", current.FacilityGuideID, input.GuideID, ErrGuideNotFound); err != nil {
			return err
		}
		if err := requireCrewPick(ctx, prop.ID, "facility_boats", current.FacilityBoatID, input.BoatID, ErrBoatNotFound); err != nil {
			return err
		}
		if input.GuideID == nil && input.BoatID == nil {
			_, err = db.Exec(ctx, "delete from facility_slot_crews where id = ?", current.ID)
		} else {
			_, err = db.Exec(ctx, `insert into facility_slot_crews (property_id, facility_id, slot_date, starts_at, ends_at, facility_guide_id, facility_boat_id)
				values (?, ?, ?, ?, ?, ?, ?) on conflict (facility_id, slot_date, starts_at, ends_at)
				do update set facility_guide_id = excluded.facility_guide_id, facility_boat_id = excluded.facility_boat_id, updated_at = now()`,
				prop.ID, f.ID, input.Date, input.StartsAt, input.EndsAt, input.GuideID, input.BoatID)
		}
		if err != nil {
			return err
		}
		return core.LogActivity(ctx, new(prop.ID), actor, "facility.slot_crew_assigned", "facility", f.ID, map[string]any{
			"date": input.Date.String(), "starts_at": input.StartsAt, "ends_at": input.EndsAt, "guide_id": input.GuideID, "boat_id": input.BoatID,
		})
	})
}

func activitySlotExists(ctx context.Context, f models.Facility, input SlotCrewInput) (bool, error) {
	if f.Kind != models.FacilityKindActivity {
		return false, nil
	}
	return db.SelectOne[bool](ctx, `select exists(select 1 from facility_sessions where facility_id = ? and starts_at = ? and ends_at = ?)
		or exists(select 1 from facility_bookings where facility_id = ? and booking_date = ? and starts_at = ? and ends_at = ? and status <> 'cancelled')`,
		f.ID, input.StartsAt, input.EndsAt, f.ID, input.Date, input.StartsAt, input.EndsAt)
}

// requireCrewPick accepts the current pick, Not set, or an available row of the property.
func requireCrewPick(ctx context.Context, propertyID int64, table string, current, picked *int64, refusal error) error {
	if picked == nil || sameID(current, picked) {
		return nil
	}
	ok, err := db.SelectOne[bool](ctx, "select exists(select 1 from "+table+" where property_id = ? and id = ? and active and deleted_at is null)", propertyID, *picked)
	if err != nil || !ok {
		return firstErr(err, refusal)
	}
	return nil
}

func sameID(a, b *int64) bool {
	return (a == nil && b == nil) || (a != nil && b != nil && *a == *b)
}

// Crew tables for SaveFacilityCrew and DeleteFacilityCrew.
const (
	GuidesTable = "facility_guides"
	BoatsTable  = "facility_boats"
)
