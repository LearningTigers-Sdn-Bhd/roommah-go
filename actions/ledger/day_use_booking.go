package ledger

import (
	"context"
	"errors"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/actions/inventory"
	"app/models"
)

var (
	ErrDayUsePastStatus  = errors.New("A past day-use guest must already have checked out.")
	ErrDayUseEnd         = errors.New("Enter an end after the start, with the rounded block ending before midnight.")
	ErrDayUseDate        = errors.New("Choose the current business date or a later date.")
	ErrDayUseUnit        = errors.New("Choose a specific unit for day use.")
	ErrDayUseOptions     = errors.New("Day use requires a staff booking with a standard price or an entered amount.")
	ErrDayUseAction      = errors.New("Use the day-use stay actions for this booking.")
	ErrDayUseNotExtended = errors.New("day_use_not_extended")
)

type dayUseBooking struct {
	start, end int
	amount     numeric.Decimal
}

func DayUseSlot(clock string, hours int) (int, int, error) {
	start, err := inventory.ParseLocalClock(clock)
	if err != nil || start%30 != 0 || hours < 1 || hours > 23 || start+hours*60 >= 1440 {
		return 0, 0, inventory.ErrDayUseTimes
	}
	return start, start + hours*60, nil
}

func prepareDayUse(ctx context.Context, prop *models.Property, plan models.RatePlan, input CreateStayInput, actualEnd string, late bool) (dayUseBooking, error) {
	if input.BedID != nil || input.WholeUnitID != nil {
		return dayUseBooking{}, inventory.ErrDayUseBedType
	}
	if actualEnd == "" && input.ArrivalDate.Before(prop.BusinessDate) {
		return dayUseBooking{}, ErrDayUseDate
	}
	if input.UnitID == nil {
		return dayUseBooking{}, ErrDayUseUnit
	}
	if plan.IsComplimentary || input.DiscountID != nil || input.OwnerUseOwnerID != nil ||
		(input.FreeStayKind != "" && input.FreeStayKind != models.StayStandard) {
		return dayUseBooking{}, ErrDayUseOptions
	}
	if input.BookingSourceID != nil {
		source, err := model.Query[models.BookingSource]().WhereEq("id", *input.BookingSourceID).WhereEq("property_id", prop.ID).First(ctx)
		if err != nil {
			return dayUseBooking{}, err
		}
		if source.Type == models.SourceOTA || source.Type == models.SourceBookingEngine {
			return dayUseBooking{}, ErrDayUseOptions
		}
	}
	start, end, err := DayUseBookingSlot(input.StartTime, input.Hours, actualEnd, late)
	if err != nil {
		return dayUseBooking{}, err
	}
	if plan.IsDayPackage() && input.OverrideTotal != nil && core.TrimOptional(input.OverrideReason) == nil {
		return dayUseBooking{}, ErrReasonRequired
	}
	amount, err := inventory.QuoteDayUseWithParty(ctx, plan, input.UnitTypeID, input.ArrivalDate, start, (end-start)/60,
		input.Adults, input.ChildAges, input.OverrideTotal, late,
		input.AllowRestrictionOverride && input.RestrictionOverrideReason != nil && strings.TrimSpace(*input.RestrictionOverrideReason) != "")
	if err != nil {
		return dayUseBooking{}, err
	}
	if err := requireFreeDayUseUnit(ctx, prop.ID, input.UnitTypeID, *input.UnitID, input.ArrivalDate, start, end, 0); err != nil {
		return dayUseBooking{}, err
	}
	return dayUseBooking{start: start, end: end, amount: amount}, nil
}

func DayUseBookingSlot(clock string, hours int, actualEnd string, late bool) (int, int, error) {
	if actualEnd == "" && !late {
		return DayUseSlot(clock, hours)
	}
	start, startErr := inventory.ParseLocalClock(clock)
	if actualEnd == "" {
		end := start + hours*60
		if startErr != nil || hours < 1 || hours > 23 || end >= 1440 {
			return 0, 0, inventory.ErrDayUseTimes
		}
		return start, end, nil
	}
	end, endErr := inventory.ParseLocalClock(actualEnd)
	roundedEnd := start + (end-start+59)/60*60
	if startErr != nil || endErr != nil || end <= start || roundedEnd >= 1440 {
		return 0, 0, ErrDayUseEnd
	}
	return start, roundedEnd, nil
}

func requireFreeDayUseUnit(ctx context.Context, propertyID, unitTypeID, unitID int64, day date.Date, start, end int, exceptStayID int64) error {
	// Lock the unit as well as its type so it cannot change types during booking.
	_, err := db.SelectOne[int64](ctx, "select id from units where property_id = ? and id = ? for update", propertyID, unitID)
	if err != nil {
		return err
	}
	free, err := inventory.FreeDayUseUnits(ctx, propertyID, unitTypeID, day, start, end, exceptStayID)
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(free, func(u models.Unit) bool { return u.ID == unitID }) {
		return inventory.ErrUnitNotAvailable
	}
	return nil
}

func applyDayUseBlock(stay *models.Stay, block *dayUseBooking, override bool) {
	if block != nil {
		stay.StayType = models.StayDayUse
		stay.DayUseStart, stay.DayUseEnd = &block.start, &block.end
		stay.DayUseAmount, stay.DayUseOverride = &block.amount, override
	}
}
