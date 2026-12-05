package actions

import (
	"context"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

var ErrBookingRegistryChoice = errors.New("Choose a valid category, status and HTTPS link for this entry.")

func BookingRegistryCategories(ctx context.Context) ([]models.BookingAmenityCategory, error) {
	return model.Query[models.BookingAmenityCategory]().OrderBy("position").OrderBy("name").Get(ctx)
}

func BookingRegistryEntries(ctx context.Context) ([]models.BookingRegistryEntry, error) {
	return model.Query[models.BookingRegistryEntry]().OrderBy("position").OrderBy("name").Get(ctx)
}

func SaveBookingAmenityCategory(ctx context.Context, actor *models.User, input models.BookingAmenityCategory) error {
	if !validAmenityKind(input.Kind) {
		return ErrBookingRegistryChoice
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if input.ID == 0 {
			if err := model.Create(ctx, &input); err != nil {
				return err
			}
		} else {
			row, err := db.SelectOne[models.BookingAmenityCategory](ctx, "select * from booking_amenity_categories where id = ? for update", input.ID)
			if err != nil {
				return err
			}
			if row.Kind != input.Kind {
				return ErrBookingRegistryChoice
			}
			row.Name, row.Position = input.Name, input.Position
			if err := model.Save(ctx, &row); err != nil {
				return err
			}
		}
		return core.LogActivity(ctx, nil, actor, "booking.amenity_category_saved", "booking_amenity_category", input.ID,
			map[string]any{"kind": input.Kind, "name": input.Name, "position": input.Position})
	})
}

func SaveBookingRegistryEntry(ctx context.Context, actor *models.User, input models.BookingRegistryEntry) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := validateRegistryEntry(ctx, input); err != nil {
			return err
		}
		if input.ID == 0 {
			if err := model.Create(ctx, &input); err != nil {
				return err
			}
		} else {
			previous, err := lockBookingRegistryEntry(ctx, input.ID)
			if err != nil {
				return err
			}
			if previous.Kind != input.Kind {
				return ErrBookingRegistryChoice
			}
			input.ProposedByPropertyID, input.CreatedAt = previous.ProposedByPropertyID, previous.CreatedAt
			if err := model.Save(ctx, &input); err != nil {
				return err
			}
			if previous.Status != models.BookingRegistryRejected && input.Status == models.BookingRegistryRejected {
				if err := removeRejectedPlaceLinks(ctx, input, actor); err != nil {
					return err
				}
			}
		}
		return core.LogActivity(ctx, nil, actor, "booking.registry_entry_saved", "booking_registry_entry", input.ID,
			map[string]any{"kind": input.Kind, "name": input.Name, "status": input.Status, "position": input.Position})
	})
}

func validateRegistryEntry(ctx context.Context, input models.BookingRegistryEntry) error {
	if input.Kind == models.BookingNearbyPlace {
		if input.CategoryID != nil || !SafeBookingURL(input.URL) ||
			(input.Status != models.BookingRegistryApproved && input.Status != models.BookingRegistryPending && input.Status != models.BookingRegistryRejected) {
			return ErrBookingRegistryChoice
		}
		return nil
	}
	if !validAmenityKind(input.Kind) || input.CategoryID == nil || input.URL != "" ||
		(input.Status != models.BookingRegistryApproved && input.Status != models.BookingRegistryRetired) {
		return ErrBookingRegistryChoice
	}
	category, err := model.Query[models.BookingAmenityCategory]().WhereEq("id", *input.CategoryID).WhereEq("kind", input.Kind).First(ctx)
	if db.IsNotFound(err) || (err == nil && category.ID == 0) {
		return ErrBookingRegistryChoice
	}
	return err
}

func validAmenityKind(kind models.BookingRegistryKind) bool {
	return kind == models.BookingPropertyAmenity || kind == models.BookingUnitAmenity
}

func lockBookingRegistryEntry(ctx context.Context, id int64) (models.BookingRegistryEntry, error) {
	return db.SelectOne[models.BookingRegistryEntry](ctx, "select * from booking_registry_entries where id = ? for update", id)
}
