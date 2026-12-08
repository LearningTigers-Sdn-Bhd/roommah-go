package ledger

import (
	"context"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/actions/inventory"
	"app/events"
	"app/models"
)

var ErrDayUseConversion = errors.New("Only a checked-in overnight guest who arrived today can check out as day use.")

type DayUseConversionInput struct {
	StartTime   string
	EndTime     string
	RatePlanID  *int64
	Amount      *numeric.Decimal
	Reason      *string
	CollectCash bool
}

func CheckOutAsDayUse(ctx context.Context, prop *models.Property, actor *models.User, stayID int64, input DayUseConversionInput) (models.Stay, error) {
	var departure date.Date
	stay, err := db.TransactionValue(ctx, func(ctx context.Context) (models.Stay, error) {
		stay, err := LockStay(ctx, prop.ID, stayID)
		if err != nil {
			return stay, err
		}
		departure = stay.DepartureDate
		return checkOutAsDayUseTx(ctx, prop, actor, stay, input)
	})
	if err != nil {
		return models.Stay{}, err
	}
	dispatchPostStayTransitionEffects(ctx, prop, actor, stay, models.StayCheckedOut)
	_ = event.Dispatch(ctx, events.ChannelARIDirty{
		PropertyID: prop.ID, UnitTypeID: stay.UnitTypeID, Kind: models.ARIKindAvailability,
		From: stay.ArrivalDate, To: departure.AddDays(-1),
	})
	return stay, nil
}

func checkOutAsDayUseTx(ctx context.Context, prop *models.Property, actor *models.User, stay models.Stay, input DayUseConversionInput) (models.Stay, error) {
	if stay.IsDayUse() || stay.Status != models.StayCheckedIn || stay.UnitID == nil || stay.BedID != nil || stay.ArrivalDate != prop.BusinessDate {
		return stay, ErrDayUseConversion
	}
	if core.PropertyToday(ctx, prop.ID) != prop.BusinessDate {
		return stay, ErrDayUseAuditPending
	}
	if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
		return stay, err
	}
	if _, err := LockUnitType(ctx, prop.ID, stay.UnitTypeID); err != nil {
		return stay, err
	}
	block, planID, actualEnd, err := conversionTerms(ctx, prop, stay, input)
	if err != nil {
		return stay, err
	}
	previous := stay.DepartureDate
	if err := removeConvertedNights(ctx, stay); err != nil {
		return stay, err
	}
	stay.StayType, stay.DepartureDate, stay.RatePlanID = models.StayDayUse, stay.ArrivalDate, planID
	stay.DayUseStart, stay.DayUseEnd = &block.start, &block.end
	stay.DayUseAmount, stay.DayUseOverride = &block.amount, input.Amount != nil
	stay.Status = models.StayCheckedOut
	stay.CheckedOutAt = new(dayUseTimestamp(ctx, prop.ID, stay.ArrivalDate, actualEnd))
	setDayUseVacated(&stay, stay.ArrivalDate, actualEnd)
	if err := model.Save(ctx, &stay); err != nil {
		return stay, err
	}
	if err := postUndatedAddOns(ctx, prop, actor, stay); err != nil {
		return stay, err
	}
	if err := postDayUse(ctx, prop, actor, stay); err != nil {
		return stay, err
	}
	if input.CollectCash {
		if err := collectDayUseWalkInPaymentTx(ctx, prop, actor, stay, DayUseWalkIn{}); err != nil {
			return stay, err
		}
	}
	if _, _, _, err := settleEarlyCheckOutFolioTx(ctx, prop, actor, stay, EarlyCheckOutInput{}); err != nil {
		return stay, err
	}
	if err := runStayTransitionSideEffectsTx(ctx, prop, actor, stay, models.StayCheckedOut); err != nil {
		return stay, err
	}
	return stay, core.LogActivity(ctx, &prop.ID, actor, "reservation.unit_checked_out_as_day_use", "stay", stay.ID, map[string]any{
		"old_departure": previous.String(), "day_use_amount": block.amount.String(), "reason": core.TrimOptional(input.Reason),
	})
}

func conversionTerms(ctx context.Context, prop *models.Property, stay models.Stay, input DayUseConversionInput) (dayUseBooking, int64, int, error) {
	now := date.Now(ctx).In(core.PropertyLocation(ctx, prop.ID))
	nowMinutes := now.Hour()*60 + now.Minute()
	if input.StartTime == "" && stay.CheckedInAt != nil {
		input.StartTime = stay.CheckedInAt.In(now.Location()).Format("15:04")
	}
	if input.EndTime == "" {
		input.EndTime = models.ClockLabel(nowMinutes)
	}
	start, startErr := inventory.ParseLocalClock(input.StartTime)
	actualEnd, endErr := inventory.ParseLocalClock(input.EndTime)
	if startErr != nil || endErr != nil || start >= 23*60 || actualEnd <= start || actualEnd > nowMinutes {
		return dayUseBooking{}, 0, 0, ErrDayUseEnd
	}
	hours := min((actualEnd-start+59)/60, (1439-start)/60)
	end := start + hours*60
	if err := requireFreeDayUseUnit(ctx, prop.ID, stay.UnitTypeID, *stay.UnitID, stay.ArrivalDate, start, end, stay.ID); err != nil {
		return dayUseBooking{}, 0, 0, err
	}
	planID := stay.RatePlanID
	if input.RatePlanID != nil {
		planID = *input.RatePlanID
	}
	plan, err := FindActiveRatePlan(ctx, prop.ID, stay.UnitTypeID, planID)
	if err != nil {
		return dayUseBooking{}, 0, 0, err
	}
	if input.RatePlanID != nil && plan.PricingBasis != models.PricingDayUse {
		return dayUseBooking{}, 0, 0, inventory.ErrDayUsePlan
	}
	// The guest already used the unit. Apply the plan's durations and prices without its selling window or stop sell.
	plan.DayUseFrom, plan.DayUseUntil = nil, nil
	if input.RatePlanID == nil {
		plan.CompanyAccess = models.RatePlanEveryone
	}
	amount, err := inventory.QuoteDayUse(ctx, plan, stay.UnitTypeID, stay.ArrivalDate, start, hours, input.Amount, false, true)
	return dayUseBooking{start: start, end: end, amount: amount}, planID, actualEnd, err
}

func removeConvertedNights(ctx context.Context, stay models.Stay) error {
	posted, err := db.SelectOne[bool](ctx, `select exists (
		select 1 from stay_nights n join folio_lines l on l.source_type = 'stay_night' and l.source_id = n.id
		where n.stay_id = ?)`, stay.ID)
	if err != nil {
		return err
	}
	if posted {
		return ErrNightAlreadyPosted
	}
	if _, err := db.Exec(ctx, "delete from stay_nights where stay_id = ?", stay.ID); err != nil {
		return err
	}
	_, err = db.Exec(ctx, `delete from stay_add_ons where stay_id = ? and folio_line_id is null
		and (nightly or service_date > ?)`, stay.ID, stay.ArrivalDate)
	return err
}
