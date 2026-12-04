package actions

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var (
	ErrNoAvailability      = errors.New("no units are available for the selected dates")
	ErrUnitNotAvailable    = errors.New("the selected unit is already booked for those dates")
	ErrInvalidStayDates    = errors.New("departure date must be after arrival date")
	ErrRatePlanMismatch    = errors.New("rate plan is inactive or does not belong to this unit type")
	ErrAdultsExceedUnitMax = errors.New("adult count exceeds unit type maximum occupancy")
)

type CreateStayInput struct {
	UnitTypeID    int64
	UnitID        *int64
	RatePlanID    int64
	ArrivalDate   date.Date
	DepartureDate date.Date
	Adults        int
	GuestName     string
	GuestEmail    *string
	GuestPhone    *string
	Notes         *string
}

func CreateStay(ctx context.Context, prop *models.Property, actor *models.User, input CreateStayInput) (models.Stay, error) {
	if !input.DepartureDate.After(input.ArrivalDate) {
		return models.Stay{}, ErrInvalidStayDates
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (models.Stay, error) {
		unitType, err := lockUnitType(ctx, prop.ID, input.UnitTypeID)
		if err != nil {
			return models.Stay{}, err
		}
		if input.Adults < 1 || input.Adults > unitType.MaxAdults {
			return models.Stay{}, ErrAdultsExceedUnitMax
		}

		plan, err := findActiveRatePlan(ctx, prop.ID, unitType.ID, input.RatePlanID)
		if err != nil {
			return models.Stay{}, err
		}

		unit, err := pickUnitForStay(ctx, prop.ID, unitType.ID, input.UnitID, input.ArrivalDate, input.DepartureDate)
		if err != nil {
			return models.Stay{}, err
		}

		guest, err := findOrCreateGuest(ctx, prop.ID, input.GuestName, input.GuestEmail, input.GuestPhone)
		if err != nil {
			return models.Stay{}, err
		}

		return insertStayAndNights(ctx, prop, actor, unitType, unit, plan, guest, input)
	})
}

func lockUnitType(ctx context.Context, propertyID, unitTypeID int64) (models.UnitType, error) {
	unitType, err := db.SelectOne[models.UnitType](
		ctx,
		"select * from unit_types where id = ? and property_id = ? and archived_at is null for update",
		unitTypeID, propertyID,
	)
	if err != nil {
		return models.UnitType{}, err
	}

	return unitType, nil
}

func findActiveRatePlan(ctx context.Context, propertyID, unitTypeID, ratePlanID int64) (models.RatePlan, error) {
	plan, err := model.Query[models.RatePlan]().
		WhereEq("id", ratePlanID).
		WhereEq("property_id", propertyID).
		WhereEq("unit_type_id", unitTypeID).
		WhereEq("active", true).
		First(ctx)
	if db.IsNotFound(err) {
		return models.RatePlan{}, ErrRatePlanMismatch
	}

	return plan, err
}

func pickUnitForStay(ctx context.Context, propertyID, unitTypeID int64, requested *int64, arrival, departure date.Date) (models.Unit, error) {
	if requested != nil {
		unit, err := model.Query[models.Unit]().
			WhereEq("id", *requested).
			WhereEq("property_id", propertyID).
			WhereEq("unit_type_id", unitTypeID).
			WhereEq("status", models.UnitAvailable).
			First(ctx)
		if db.IsNotFound(err) {
			return models.Unit{}, ErrUnitNotAvailable
		}
		if err != nil {
			return models.Unit{}, err
		}

		free, err := IsUnitFree(ctx, propertyID, unit.ID, arrival, departure)
		if err != nil {
			return models.Unit{}, err
		}
		if !free {
			return models.Unit{}, ErrUnitNotAvailable
		}

		return unit, nil
	}

	freeUnits, err := FreeUnits(ctx, propertyID, unitTypeID, arrival, departure)
	if err != nil {
		return models.Unit{}, err
	}
	if len(freeUnits) == 0 {
		return models.Unit{}, ErrNoAvailability
	}

	return freeUnits[0], nil
}

func findOrCreateGuest(ctx context.Context, propertyID int64, name string, email, phone *string) (models.Guest, error) {
	if email != nil && strings.TrimSpace(*email) != "" {
		normalized := strings.ToLower(strings.TrimSpace(*email))
		existing, err := model.Query[models.Guest]().
			WhereEq("property_id", propertyID).
			WhereEq("email", normalized).
			First(ctx)
		if err == nil {
			return existing, nil
		}
		if !db.IsNotFound(err) {
			return models.Guest{}, err
		}
		email = &normalized
	}

	guest := models.Guest{
		PropertyID: propertyID,
		Name:       strings.TrimSpace(name),
		Email:      email,
		Phone:      phone,
	}
	if err := model.Create(ctx, &guest); err != nil {
		return models.Guest{}, err
	}

	return guest, nil
}

func insertStayAndNights(
	ctx context.Context,
	prop *models.Property,
	actor *models.User,
	unitType models.UnitType,
	unit models.Unit,
	plan models.RatePlan,
	guest models.Guest,
	input CreateStayInput,
) (models.Stay, error) {
	ref, err := nextStayReference(ctx, prop.ID, prop.Code)
	if err != nil {
		return models.Stay{}, err
	}

	var createdBy *int64
	if actor != nil {
		createdBy = new(actor.ID)
	}

	stay := models.Stay{
		PropertyID:    prop.ID,
		Reference:     ref,
		GuestID:       guest.ID,
		UnitTypeID:    unitType.ID,
		UnitID:        unit.ID,
		RatePlanID:    plan.ID,
		ArrivalDate:   input.ArrivalDate,
		DepartureDate: input.DepartureDate,
		Adults:        input.Adults,
		Status:        models.StayConfirmed,
		Notes:         input.Notes,
		CreatedBy:     createdBy,
	}
	if err := model.Create(ctx, &stay); err != nil {
		return models.Stay{}, err
	}

	for d := input.ArrivalDate; d.Before(input.DepartureDate); d = d.AddDays(1) {
		night := models.StayNight{
			StayID:     stay.ID,
			Date:       d,
			UnitID:     unit.ID,
			RatePlanID: plan.ID,
			BaseAmount: plan.NightlyRate.Round(2),
			Amount:     plan.NightlyRate.Round(2),
		}
		if err := model.Create(ctx, &night); err != nil {
			return models.Stay{}, err
		}
	}

	return stay, nil
}

func nextStayReference(ctx context.Context, propertyID int64, code string) (string, error) {
	count, err := db.SelectOne[int64](ctx, "select count(*) from stays where property_id = ?", propertyID)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%s-%05d", code, count+1), nil
}
