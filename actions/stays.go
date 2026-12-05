package actions

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/actions/core"
	"app/events"
	"app/models"
)

var (
	ErrNoAvailability            = errors.New("no units are available for the selected dates")
	ErrUnitNotAvailable          = errors.New("the selected unit is already booked for those dates")
	ErrInvalidStayDates          = errors.New("departure date must be after arrival date")
	ErrRatePlanMismatch          = errors.New("rate plan is inactive or does not belong to this unit type")
	ErrAdultsExceedUnitMax       = errors.New("adult count exceeds unit type maximum occupancy")
	ErrRestrictionBlocked        = errors.New("stay violates rate restrictions; an override permission and reason are required")
	ErrExternalReferenceRequired = errors.New("an external reference is required for OTA booking sources")
	ErrBookingSourceInvalid      = errors.New("selected booking source is invalid or inactive")
)

const shortCodeAlphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"

type CreateStayInput struct {
	TestBooking               bool
	UnitTypeID                int64
	UnitID                    *int64
	RatePlanID                int64
	BookingSourceID           *int64
	ExternalReference         *string
	ArrivalDate               date.Date
	DepartureDate             date.Date
	Adults                    int
	Children                  int
	GuestName                 string
	GuestEmail                *string
	GuestPhone                *string
	Notes                     *string
	Remarks                   map[models.RemarkKind]string
	AllowRestrictionOverride  bool
	RestrictionOverrideReason *string
}

func CreateStay(ctx context.Context, prop *models.Property, actor *models.User, input CreateStayInput) (models.Stay, error) {
	if !input.DepartureDate.After(input.ArrivalDate) {
		return models.Stay{}, ErrInvalidStayDates
	}

	stay, err := db.TransactionValue(ctx, func(ctx context.Context) (models.Stay, error) {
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
		if err := validateBookingSource(ctx, prop.ID, input.BookingSourceID, input.ExternalReference); err != nil {
			return models.Stay{}, err
		}
		if err := checkStayRestrictions(ctx, plan.ID, unitType.ID, input); err != nil {
			return models.Stay{}, err
		}

		quote, err := QuoteStay(ctx, plan, unitType, input.ArrivalDate, input.DepartureDate, input.Adults, input.Children)
		if err != nil {
			return models.Stay{}, err
		}

		unit, err := pickUnitForStay(ctx, prop.ID, unitType.ID, input.UnitID, input.ArrivalDate, input.DepartureDate)
		if err != nil {
			return models.Stay{}, err
		}
		guest, err := findOrCreateGuest(ctx, prop.ID, input.GuestName, input.GuestEmail, input.GuestPhone, nil)
		if err != nil {
			return models.Stay{}, err
		}

		return insertStayAndNights(ctx, prop, actor, unitType, &unit.ID, plan, guest, quote, input)
	})
	if err != nil {
		return models.Stay{}, err
	}

	confirmKey := fmt.Sprintf("booking_confirmation:%d", stay.ID)
	_, _ = QueueGuestEmail(ctx, prop, actor, stay.ID, models.EmailBookingConfirmation, GuestEmailOptions{
		IdempotencyKey: &confirmKey, SkipIfNoEmail: true,
	})
	_ = core.NotifyBookingCreated(ctx, prop, actor, stay)
	_ = event.Dispatch(ctx, events.ChannelARIDirty{
		PropertyID: prop.ID, UnitTypeID: stay.UnitTypeID, Kind: models.ARIKindAvailability,
		From: stay.ArrivalDate, To: stay.DepartureDate.AddDays(-1),
	})
	return stay, nil
}

func lockUnitType(ctx context.Context, propertyID, unitTypeID int64) (models.UnitType, error) {
	return db.SelectOne[models.UnitType](
		ctx,
		"select * from unit_types where id = ? and property_id = ? and archived_at is null for update",
		unitTypeID, propertyID,
	)
}

func findActiveRatePlan(ctx context.Context, propertyID, unitTypeID, ratePlanID int64) (models.RatePlan, error) {
	plan, err := model.Query[models.RatePlan]().
		WhereEq("id", ratePlanID).
		WhereEq("property_id", propertyID).
		WhereEq("active", true).
		WhereNull("archived_at").
		First(ctx)
	if db.IsNotFound(err) {
		return models.RatePlan{}, ErrRatePlanMismatch
	}
	if err != nil {
		return models.RatePlan{}, err
	}
	linked, err := isPlanLinkedToUnitType(ctx, plan.ID, unitTypeID)
	if err != nil {
		return models.RatePlan{}, err
	}
	if !linked {
		return models.RatePlan{}, ErrRatePlanMismatch
	}

	return plan, nil
}

func validateBookingSource(ctx context.Context, propertyID int64, sourceID *int64, externalRef *string) error {
	if sourceID == nil {
		return nil
	}
	src, err := model.Query[models.BookingSource]().
		WhereEq("id", *sourceID).WhereEq("property_id", propertyID).
		WhereEq("is_active", true).WhereNull("deleted_at").First(ctx)
	if db.IsNotFound(err) {
		return ErrBookingSourceInvalid
	}
	if err != nil {
		return err
	}
	if src.Type.RequiresExternalReference() && core.TrimOptional(externalRef) == nil {
		return ErrExternalReferenceRequired
	}
	return nil
}

func checkStayRestrictions(ctx context.Context, planID, unitTypeID int64, input CreateStayInput) error {
	violations, err := CheckRestrictions(ctx, planID, unitTypeID, input.ArrivalDate, input.DepartureDate)
	if err != nil || len(violations) == 0 {
		return err
	}
	if input.AllowRestrictionOverride && core.TrimOptional(input.RestrictionOverrideReason) != nil {
		return nil
	}
	return ErrRestrictionBlocked
}

func pickUnitForStay(ctx context.Context, propertyID, unitTypeID int64, requested *int64, arrival, departure date.Date) (models.Unit, error) {
	if requested != nil {
		unit, err := model.Query[models.Unit]().
			WhereEq("id", *requested).WhereEq("property_id", propertyID).
			WhereEq("unit_type_id", unitTypeID).WhereEq("status", models.UnitAvailable).
			WhereNull("archived_at").First(ctx)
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

func findOrCreateGuest(ctx context.Context, propertyID int64, name string, email, phone, nationality *string) (models.Guest, error) {
	if email != nil && strings.TrimSpace(*email) != "" {
		normalized := strings.ToLower(strings.TrimSpace(*email))
		existing, err := model.Query[models.Guest]().
			WhereEq("property_id", propertyID).WhereEq("email", normalized).WhereNull("anonymized_at").First(ctx)
		if err == nil {
			return existing, nil
		}
		if !db.IsNotFound(err) {
			return models.Guest{}, err
		}
		email = &normalized
	}

	key := normalizeNameKey(name)
	guest := models.Guest{
		PropertyID: propertyID, Name: strings.TrimSpace(name), NameKey: &key, Email: email, Phone: core.TrimOptional(phone), NationalityCode: nationality,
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
	unitID *int64,
	plan models.RatePlan,
	guest models.Guest,
	quote StayQuote,
	input CreateStayInput,
) (models.Stay, error) {
	ref, err := nextStayReference(ctx, prop.ID, prop.Code)
	if err != nil {
		return models.Stay{}, err
	}
	shortCode, err := generateShortCode(ctx, prop.ID)
	if err != nil {
		return models.Stay{}, err
	}

	var createdBy *int64
	if actor != nil {
		createdBy = new(actor.ID)
	}

	stay := models.Stay{
		PropertyID: prop.ID, Reference: ref, ShortCode: &shortCode,
		GuestID: guest.ID, UnitTypeID: unitType.ID, UnitID: unitID, RatePlanID: plan.ID, Overbooked: unitID == nil, TestBooking: input.TestBooking,
		BookingSourceID: input.BookingSourceID, ExternalReference: core.TrimOptional(input.ExternalReference),
		ArrivalDate: input.ArrivalDate, DepartureDate: input.DepartureDate,
		Adults: input.Adults, Children: max(0, input.Children),
		Status: models.StayConfirmed, Notes: core.TrimOptional(input.Notes),
		RestrictionOverrideReason: core.TrimOptional(input.RestrictionOverrideReason), CreatedBy: createdBy,
	}
	if err := model.Create(ctx, &stay); err != nil {
		return models.Stay{}, err
	}

	if err := writeStayChildren(ctx, prop, stay, unitID, plan.ID, guest.ID, quote, input.Remarks); err != nil {
		return models.Stay{}, err
	}
	err = core.LogActivity(ctx, new(prop.ID), actor, "reservation.created", "stay", stay.ID, map[string]any{"reference": stay.Reference})
	return stay, err
}

func writeStayChildren(
	ctx context.Context,
	prop *models.Property,
	stay models.Stay,
	unitID *int64,
	planID, guestID int64,
	quote StayQuote,
	remarks map[models.RemarkKind]string,
) error {
	sg := models.StayGuest{StayID: stay.ID, GuestID: guestID, IsPrimary: true}
	if err := model.Create(ctx, &sg); err != nil {
		return err
	}
	for _, qn := range quote.Nights {
		night := models.StayNight{
			StayID: stay.ID, Date: qn.Date, UnitID: unitID, RatePlanID: planID,
			BaseAmount: qn.BaseAmount, ExtraAmount: qn.ExtraAmount,
			SupplementAmount: qn.SupplementAmount, DiscountAmount: qn.DiscountAmount, Amount: qn.Amount,
		}
		if err := model.Create(ctx, &night); err != nil {
			return err
		}
	}
	for kind, body := range remarks {
		clean := strings.TrimSpace(body)
		if !models.IsValidRemarkKind(kind) || clean == "" {
			continue
		}
		rem := models.StayRemark{PropertyID: prop.ID, StayID: stay.ID, Kind: kind, Body: clean}
		if err := model.Create(ctx, &rem); err != nil {
			return err
		}
	}
	return nil
}

func nextStayReference(ctx context.Context, propertyID int64, code string) (string, error) {
	next, err := core.NextPropertySequence(ctx, "stays", propertyID)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s-%05d", code, next), nil
}

func generateShortCode(ctx context.Context, propertyID int64) (string, error) {
	maxIdx := big.NewInt(int64(len(shortCodeAlphabet)))
	for range 5 {
		buf := make([]byte, 6)
		for i := range 6 {
			n, err := rand.Int(rand.Reader, maxIdx)
			if err != nil {
				return "", err
			}
			buf[i] = shortCodeAlphabet[n.Int64()]
		}
		code := string(buf)
		exists, err := db.SelectOne[bool](ctx, "select exists(select 1 from stays where property_id = ? and short_code = ?)", propertyID, code)
		if err != nil {
			return "", err
		}
		if !exists {
			return code, nil
		}
	}
	return "", errors.New("could not allocate unique reservation short code")
}
