package booking

import (
	"context"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/actions/ledger"
	"app/models"
)

var ErrBookingRegistryUnavailable = errors.New("This registry entry is unavailable for the selected property or unit type.")

type RegistryPick struct {
	ID          int64                      `json:"id"`
	Kind        models.BookingRegistryKind `json:"kind"`
	Name        string                     `json:"name"`
	Category    string                     `json:"category"`
	Retired     bool                       `json:"retired"`
	Active      bool                       `json:"active"`
	DisplayName string                     `json:"display_name"`
	Description string                     `json:"description"`
	Position    int                        `json:"position"`
}

func BookingRegistryPicks(ctx context.Context, propertyID int64, unitTypeID *int64) ([]RegistryPick, error) {
	return db.Select[RegistryPick](ctx, `
		select e.id, e.kind, e.name, coalesce(c.name, '') as category, e.status = 'retired' as retired,
			coalesce(l.active, false) as active, coalesce(l.display_name, '') as display_name,
			coalesce(l.description, '') as description, coalesce(l.position, e.position) as position
		from booking_registry_entries e
		left join booking_amenity_categories c on c.id = e.category_id
		left join booking_registry_links l on l.entry_id = e.id and l.property_id = ? and l.unit_type_id is not distinct from ?::bigint
		where case when ?::bigint is null then e.kind in ('property_amenity', 'nearby') else e.kind = 'unit_amenity' end
			and (e.status = 'approved' or (e.status = 'pending' and e.proposed_by_property_id = ?)
				or (e.status = 'retired' and l.active))
		order by e.kind, c.position nulls last, c.name, coalesce(l.position, e.position), e.name
	`, propertyID, unitTypeID, unitTypeID, propertyID)
}

func SaveBookingRegistryLink(ctx context.Context, prop *models.Property, actor *models.User, input models.BookingRegistryLink) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		entry, err := lockBookingRegistryEntry(ctx, input.EntryID)
		if db.IsNotFound(err) {
			return ErrBookingRegistryUnavailable
		}
		if err != nil {
			return err
		}
		return saveBookingRegistryLinkTx(ctx, prop, actor, input, entry)
	})
}

func saveBookingRegistryLinkTx(ctx context.Context, prop *models.Property, actor *models.User, input models.BookingRegistryLink, entry models.BookingRegistryEntry) error {
	room := input.UnitTypeID != nil
	if room != (entry.Kind == models.BookingUnitAmenity) || entry.Status == models.BookingRegistryRejected ||
		(entry.Status == models.BookingRegistryPending && (entry.ProposedByPropertyID == nil || *entry.ProposedByPropertyID != prop.ID)) {
		return ErrBookingRegistryUnavailable
	}
	if room {
		if _, err := ledger.LockUnitType(ctx, prop.ID, *input.UnitTypeID); err != nil {
			return err
		}
	}
	link, err := db.SelectOne[models.BookingRegistryLink](ctx, `
		select * from booking_registry_links where property_id = ? and unit_type_id is not distinct from ?::bigint and entry_id = ? for update
	`, prop.ID, input.UnitTypeID, entry.ID)
	if err != nil && !db.IsNotFound(err) {
		return err
	}
	if entry.Status == models.BookingRegistryRetired && input.Active && !link.Active {
		return ErrBookingRegistryUnavailable
	}
	if input.DisplayName == entry.Name || entry.Kind != models.BookingNearbyPlace {
		input.DisplayName = ""
	}
	if entry.Kind != models.BookingNearbyPlace {
		input.Description = ""
	}
	if link.Active == input.Active && link.DisplayName == input.DisplayName && link.Description == input.Description && link.Position == input.Position {
		return nil
	}
	input.ID, input.PropertyID, input.CreatedAt = link.ID, prop.ID, link.CreatedAt
	if input.ID == 0 {
		err = model.Create(ctx, &input)
	} else {
		err = model.Save(ctx, &input)
	}
	if err != nil {
		return err
	}
	return core.LogActivity(ctx, &prop.ID, actor, "booking.registry_selection_updated", "booking_registry_link", input.ID,
		map[string]any{"entry_id": entry.ID, "active": input.Active, "unit_type_id": input.UnitTypeID, "display_name": input.DisplayName})
}

func ProposeNearbyBookingPlace(ctx context.Context, prop *models.Property, actor *models.User, name, link string) error {
	if !SafeBookingURL(link) {
		return ErrBookingRegistryChoice
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, `
			insert into booking_registry_entries (kind, proposed_by_property_id, name, url, status, position)
			values ('nearby', ?, ?, ?, 'pending', 0)
			on conflict (url) where kind = 'nearby' do nothing
		`, prop.ID, name, link); err != nil {
			return err
		}
		entry, err := db.SelectOne[models.BookingRegistryEntry](ctx, "select * from booking_registry_entries where kind = 'nearby' and url = ? for update", link)
		if err != nil {
			return err
		}
		return saveBookingRegistryLinkTx(ctx, prop, actor, models.BookingRegistryLink{EntryID: entry.ID, Active: true}, entry)
	})
}
