package actions

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

var (
	ErrBookingSourceNameTaken   = errors.New("a booking source with this name already exists")
	ErrBookingSourceTypeInvalid = errors.New("staff can only create Direct or OTA booking sources")
	ErrBookingSourceSystemLock  = errors.New("system booking sources cannot be renamed, disabled, or deleted")
	ErrBookingSourceInUse       = errors.New("this booking source is used by an open reservation; deactivate it instead")
)

type BookingSourceInput struct {
	Name         string
	Type         models.BookingSourceType
	IsActive     bool
	BadgeIcon    *string
	BadgeLetters *string
	BadgeColor   string
}

func SeedBookingSources(ctx context.Context, prop *models.Property) error {
	existingCount, err := db.SelectOne[int64](ctx, "select count(*) from booking_sources where property_id = ?", prop.ID)
	if err != nil {
		return err
	}

	if existingCount == 0 {
		defaults := []struct {
			name, icon, color string
			order             int
		}{
			{"Phone", "phone", "gray", 1},
			{"WhatsApp", "message-circle", "green", 2},
			{"Email", "mail", "blue", 3},
		}
		for _, d := range defaults {
			icon := d.icon
			src := models.BookingSource{
				PropertyID: prop.ID, Name: d.name, Type: models.SourceDirect,
				IsSystem: false, IsActive: true, SortOrder: d.order,
				BadgeIcon: &icon, BadgeColor: d.color,
			}
			if err := model.Create(ctx, &src); err != nil {
				return err
			}
		}
	}

	systems := []struct {
		name, icon, color string
		sourceType        models.BookingSourceType
		order             int
	}{
		{"Company / Travel agent", "briefcase-business", "amber", models.SourceCompany, 1000},
		{"Walk-in", "footprints", "teal", models.SourceWalkIn, 1001},
		{"Booking Engine", "globe", "violet", models.SourceBookingEngine, 1002},
	}
	for _, s := range systems {
		exists, err := db.SelectOne[bool](ctx, `
			select exists(select 1 from booking_sources where property_id = ? and type = ? and is_system = true and deleted_at is null)
		`, prop.ID, s.sourceType)
		if err != nil {
			return err
		}
		if exists {
			continue
		}
		icon := s.icon
		src := models.BookingSource{
			PropertyID: prop.ID, Name: s.name, Type: s.sourceType,
			IsSystem: true, IsActive: true, SortOrder: s.order,
			BadgeIcon: &icon, BadgeColor: s.color,
		}
		if err := model.Create(ctx, &src); err != nil {
			return err
		}
	}

	return nil
}

func CreateBookingSource(ctx context.Context, prop *models.Property, actor *models.User, input BookingSourceInput) (models.BookingSource, error) {
	if !input.Type.StaffCanCreate() {
		return models.BookingSource{}, ErrBookingSourceTypeInvalid
	}
	name := strings.TrimSpace(input.Name)

	return db.TransactionValue(ctx, func(ctx context.Context) (models.BookingSource, error) {
		taken, err := bookingSourceNameTaken(ctx, prop.ID, name, 0)
		if err != nil {
			return models.BookingSource{}, err
		}
		if taken {
			return models.BookingSource{}, ErrBookingSourceNameTaken
		}

		color := strings.TrimSpace(input.BadgeColor)
		if color == "" {
			color = "gray"
		}
		src := models.BookingSource{
			PropertyID:   prop.ID,
			Name:         name,
			Type:         input.Type,
			IsActive:     true,
			BadgeIcon:    core.TrimOptional(input.BadgeIcon),
			BadgeLetters: core.TrimOptional(input.BadgeLetters),
			BadgeColor:   color,
		}
		if err := model.Create(ctx, &src); err != nil {
			return models.BookingSource{}, err
		}
		err = core.LogActivity(ctx, new(prop.ID), actor, "booking_source.created", "booking_source", src.ID, map[string]any{"name": src.Name})
		return src, err
	})
}

func UpdateBookingSource(ctx context.Context, prop *models.Property, actor *models.User, sourceID int64, input BookingSourceInput) (models.BookingSource, error) {
	name := strings.TrimSpace(input.Name)

	return db.TransactionValue(ctx, func(ctx context.Context) (models.BookingSource, error) {
		src, err := model.Query[models.BookingSource]().WhereEq("id", sourceID).WhereEq("property_id", prop.ID).WhereNull("deleted_at").First(ctx)
		if err != nil {
			return models.BookingSource{}, err
		}
		if src.IsSystem && (name != src.Name || !input.IsActive) {
			return models.BookingSource{}, ErrBookingSourceSystemLock
		}
		if taken, err := bookingSourceNameTaken(ctx, prop.ID, name, src.ID); err != nil || taken {
			if err != nil {
				return models.BookingSource{}, err
			}
			return models.BookingSource{}, ErrBookingSourceNameTaken
		}

		color := strings.TrimSpace(input.BadgeColor)
		if color == "" {
			color = src.BadgeColor
		}
		_, err = db.Exec(ctx, `
			update booking_sources
			set name = ?, is_active = ?, badge_icon = ?, badge_letters = ?, badge_color = ?, updated_at = ?
			where id = ?
		`, name, input.IsActive, core.TrimOptional(input.BadgeIcon), core.TrimOptional(input.BadgeLetters), color, date.Now(ctx), src.ID)
		if err != nil {
			return models.BookingSource{}, err
		}

		updated, err := model.Find[models.BookingSource](ctx, src.ID)
		if err != nil {
			return models.BookingSource{}, err
		}
		err = core.LogActivity(ctx, new(prop.ID), actor, "booking_source.updated", "booking_source", src.ID, map[string]any{"name": updated.Name})
		return updated, err
	})
}

func DeleteBookingSource(ctx context.Context, prop *models.Property, actor *models.User, sourceID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		src, err := model.Query[models.BookingSource]().WhereEq("id", sourceID).WhereEq("property_id", prop.ID).WhereNull("deleted_at").First(ctx)
		if err != nil {
			return err
		}
		if src.IsSystem {
			return ErrBookingSourceSystemLock
		}

		used, err := db.SelectOne[bool](ctx, `
			select exists(select 1 from stays where property_id = ? and booking_source_id = ? and status in ('confirmed', 'checked_in'))
		`, prop.ID, src.ID)
		if err != nil {
			return err
		}
		if used {
			return ErrBookingSourceInUse
		}

		now := date.Now(ctx)
		if _, err := db.Exec(ctx, "update booking_sources set deleted_at = ?, updated_at = ? where id = ?", now, now, src.ID); err != nil {
			return err
		}
		return core.LogActivity(ctx, new(prop.ID), actor, "booking_source.deleted", "booking_source", src.ID, map[string]any{"name": src.Name})
	})
}

func bookingSourceNameTaken(ctx context.Context, propertyID int64, name string, ignoreID int64) (bool, error) {
	return db.SelectOne[bool](ctx, `
		select exists(select 1 from booking_sources where property_id = ? and deleted_at is null and lower(name) = lower(?) and id <> ?)
	`, propertyID, name, ignoreID)
}
