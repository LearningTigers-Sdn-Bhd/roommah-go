package transport

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

type VehicleInput struct {
	Mode         models.TransportMode `json:"mode"`
	Name         string               `json:"name"`
	Registration *string              `json:"registration"`
	Seats        *int                 `json:"seats"`
	Active       *bool                `json:"active"`
}

// SaveVehicle adds a vehicle (id 0) or changes one. The mode is set once: an edit keeps it.
func SaveVehicle(ctx context.Context, prop *models.Property, actor *models.User, id int64, input VehicleInput) (models.TransportVehicle, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.TransportVehicle, error) {
		vehicle := models.TransportVehicle{PropertyID: prop.ID, Mode: input.Mode, Active: true}
		if id > 0 {
			found, err := db.SelectOne[models.TransportVehicle](ctx, "select * from transport_vehicles where property_id = ? and id = ? and archived_at is null for update", prop.ID, id)
			if db.IsNotFound(err) {
				return vehicle, ErrNotFound
			}
			if err != nil {
				return vehicle, err
			}
			vehicle = found
		}
		if err := requireMode(ctx, prop, vehicle.Mode); err != nil {
			return vehicle, err
		}
		if err := checkFleetName(input.Name); err != nil {
			return vehicle, err
		}
		registration, ok := trimmed(input.Registration, 30)
		if !ok {
			return vehicle, refuse("registration", "registration", "Enter a registration of at most 30 characters.")
		}
		if input.Seats != nil && (*input.Seats < 1 || *input.Seats > 9999) {
			return vehicle, refuse("seats", "seats", "Enter seats from 1 to 9999, or leave it empty for no limit.")
		}
		vehicle.Name, vehicle.Registration, vehicle.Seats = strings.TrimSpace(input.Name), registration, input.Seats
		if input.Active != nil {
			vehicle.Active = *input.Active
		}
		if err := saveUnique(ctx, &vehicle, id == 0, "name", "A vehicle of this mode already has this name."); err != nil {
			return vehicle, err
		}
		return vehicle, logSaved(ctx, prop, actor, "transport_vehicle", vehicle.ID, id == 0, map[string]any{"name": vehicle.Name, "mode": vehicle.Mode})
	})
}

type CrewInput struct {
	Name     string  `json:"name"`
	Phone    *string `json:"phone"`
	WorksFor *string `json:"works_for"`
	Active   *bool   `json:"active"`
}

// SaveCrewMember adds a crew member (id 0) or changes one. Works for empty means own staff.
func SaveCrewMember(ctx context.Context, prop *models.Property, actor *models.User, id int64, input CrewInput) (models.TransportCrewMember, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.TransportCrewMember, error) {
		member := models.TransportCrewMember{PropertyID: prop.ID, Active: true}
		if id > 0 {
			found, err := db.SelectOne[models.TransportCrewMember](ctx, "select * from transport_crew where property_id = ? and id = ? and archived_at is null for update", prop.ID, id)
			if db.IsNotFound(err) {
				return member, ErrNotFound
			}
			if err != nil {
				return member, err
			}
			member = found
		}
		if err := checkFleetName(input.Name); err != nil {
			return member, err
		}
		phone, okPhone := trimmed(input.Phone, 30)
		worksFor, okWorks := trimmed(input.WorksFor, 60)
		if !okPhone {
			return member, refuse("phone", "phone", "Enter a phone of at most 30 characters.")
		}
		if !okWorks {
			return member, refuse("works_for", "works_for", "Enter a company of at most 60 characters.")
		}
		member.Name, member.Phone, member.WorksFor = strings.TrimSpace(input.Name), phone, worksFor
		if input.Active != nil {
			member.Active = *input.Active
		}
		if err := saveUnique(ctx, &member, id == 0, "name", "A crew member already has this name."); err != nil {
			return member, err
		}
		return member, logSaved(ctx, prop, actor, "transport_crew", member.ID, id == 0, map[string]any{"name": member.Name})
	})
}

func checkFleetName(value string) error {
	if length := len([]rune(strings.TrimSpace(value))); length == 0 || length > 60 {
		return refuse("name", "name", "Enter a name of at most 60 characters.")
	}
	return nil
}

func saveUnique[T any](ctx context.Context, row *T, create bool, field, message string) error {
	var err error
	if create {
		err = model.Create(ctx, row)
	} else {
		err = model.Save(ctx, row)
	}
	if db.IsUniqueViolation(err) {
		return refuse("duplicate", field, message)
	}
	return err
}

func logSaved(ctx context.Context, prop *models.Property, actor *models.User, subject string, id int64, created bool, props map[string]any) error {
	event := subject + ".updated"
	if created {
		event = subject + ".created"
	}
	return core.LogActivity(ctx, &prop.ID, actor, event, subject, id, props)
}

// Vehicles lists the vehicles of the given modes, boats first, then by name.
func Vehicles(ctx context.Context, propertyID int64, modes []models.TransportMode) ([]models.TransportVehicle, error) {
	return db.Select[models.TransportVehicle](ctx, `
		select * from transport_vehicles where property_id = ? and archived_at is null and mode = any(?)
		order by mode = 'road', lower(name), id`, propertyID, modeStrings(modes))
}

// Crew lists every crew member by name.
func Crew(ctx context.Context, propertyID int64) ([]models.TransportCrewMember, error) {
	return db.Select[models.TransportCrewMember](ctx, "select * from transport_crew where property_id = ? and archived_at is null order by lower(name), id", propertyID)
}

func modeStrings(modes []models.TransportMode) []string {
	out := make([]string, len(modes))
	for i, mode := range modes {
		out[i] = string(mode)
	}
	return out
}
