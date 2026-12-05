package booking

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

func publicRegistryContent(ctx context.Context, propertyID int64) ([]models.BookingContent, error) {
	return db.Select[models.BookingContent](ctx, `
		select -l.id as id, l.property_id,
			case when e.kind = 'nearby' then 'nearby' else 'amenity' end as kind,
			coalesce(nullif(l.display_name, ''), e.name) as name, l.description, e.url, l.active
		from booking_registry_links l
		join booking_registry_entries e on e.id = l.entry_id
		left join booking_amenity_categories c on c.id = e.category_id
		where l.property_id = ? and l.unit_type_id is null and l.active
			and e.kind in ('property_amenity','nearby')
 and (e.status in ('approved','retired') or (e.status = 'pending' and e.proposed_by_property_id = l.property_id))
		order by e.kind, c.position nulls last, l.position, e.position, e.name
	`, propertyID)
}

func removeRejectedPlaceLinks(ctx context.Context, entry models.BookingRegistryEntry, actor *models.User) error {
	links, err := db.Select[models.BookingRegistryLink](ctx, `
		with previous as (
			select * from booking_registry_links where entry_id = ? and (active or display_name <> '' or description <> '') for update
		)
		update booking_registry_links l set active = false, display_name = '', description = '', updated_at = now()
		from previous p where l.id = p.id returning p.*
	`, entry.ID)
	if err != nil {
		return err
	}
	for _, link := range links {
		name := entry.Name
		if link.DisplayName != "" {
			name = link.DisplayName
		}
		if err := core.LogActivity(ctx, &link.PropertyID, actor, "booking.nearby_place_removed", "booking_registry_link", link.ID,
			map[string]any{"name": name, "entry_id": entry.ID}); err != nil {
			return err
		}
		if err := notifyNearbyPlaceRemoved(ctx, link.PropertyID, name); err != nil {
			return err
		}
	}
	return nil
}

func notifyNearbyPlaceRemoved(ctx context.Context, propertyID int64, place string) error {
	ownerID, err := db.SelectOne[int64](ctx, `
		select u.id from property_memberships m
		join users u on u.id = m.user_id
		join roles r on r.id = m.role_id and r.property_id = m.property_id
		where m.property_id = ? and m.deactivated_at is null and u.deactivated_at is null and r.default_role = 'owner'
		order by u.id limit 1
	`, propertyID)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	prop, err := model.Find[models.Property](ctx, propertyID)
	if err != nil {
		return err
	}
	return model.Create(ctx, &models.StaffNotification{
		PropertyID: propertyID, UserID: ownerID, NotificationType: models.NotifNearbyPlaceRemoved,
		Title: "Nearby place removed", Body: fmt.Sprintf("%s was removed from your nearby places.", place),
		ActionURL: "/p/" + prop.Code + "/settings/booking-website/registry",
	})
}
