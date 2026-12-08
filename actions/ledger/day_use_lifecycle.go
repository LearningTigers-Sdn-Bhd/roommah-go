package ledger

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/actions/access"
	"app/actions/core"
	"app/actions/inventory"
	"app/models"
)

var ErrDayUseCheckInDate = errors.New("Check in a day-use booking on its business date.")

func prepareDayUseTransition(ctx context.Context, prop *models.Property, stay *models.Stay, next models.StayStatus) error {
	switch next {
	case models.StayCheckedIn:
		if prop.BusinessDate != stay.ArrivalDate {
			return ErrDayUseCheckInDate
		}
		return EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate)
	case models.StayNoShow:
		if prop.BusinessDate.Before(stay.ArrivalDate) {
			return ErrArrivalNotReached
		}
	case models.StayConfirmed:
		if err := reinstateDayUse(ctx, prop, stay); err != nil {
			return err
		}
		stay.CancelledAt = nil
	case models.StayCheckedOut:
		now := date.Now(ctx).In(core.PropertyLocation(ctx, prop.ID))
		setDayUseVacated(stay, core.PropertyToday(ctx, prop.ID), now.Hour()*60+now.Minute())
	}
	return nil
}

func reinstateDayUse(ctx context.Context, prop *models.Property, stay *models.Stay) error {
	if stay.ArrivalDate.Before(prop.BusinessDate) {
		return ErrDayUseDate
	}
	if _, err := LockUnitType(ctx, prop.ID, stay.UnitTypeID); err != nil {
		return err
	}
	if err := requireFreeDayUseUnit(ctx, prop.ID, stay.UnitTypeID, *stay.UnitID, stay.ArrivalDate, *stay.DayUseStart, *stay.DayUseEnd, stay.ID); err != nil {
		return err
	}
	if stay.DayUseOverride {
		return nil
	}
	plan, err := FindActiveRatePlan(ctx, prop.ID, stay.UnitTypeID, stay.RatePlanID)
	if err != nil {
		return err
	}
	amount, err := inventory.QuoteDayUse(ctx, plan, stay.UnitTypeID, stay.ArrivalDate, *stay.DayUseStart,
		(*stay.DayUseEnd-*stay.DayUseStart)/60, nil, false, false)
	if err == nil {
		stay.DayUseAmount = &amount
	}
	return err
}

func dayUseKey(stayID int64) string {
	return fmt.Sprintf("dayuse:%d", stayID)
}

func postDayUse(ctx context.Context, prop *models.Property, actor *models.User, stay models.Stay) error {
	codeID, err := db.SelectOne[int64](ctx, "select id from transaction_codes where property_id = ? and system_key = ?", prop.ID, models.DayUseRevenueKey)
	if err != nil {
		return err
	}
	folio, err := targetFolioForCharge(ctx, prop, stay, chargeRoutingKey{CodeID: &codeID, Category: models.CatUnit})
	if err != nil {
		return err
	}
	if err := requireChargeFolioOpen(ctx, prop.ID, folio); err != nil {
		return err
	}
	taxes, err := TaxesForStay(ctx, prop, stay)
	if err != nil {
		return err
	}
	_, err = writeFolioChargeLines(ctx, prop, actor, folio.ID, "stay_day_use", stay.ID, nil, stay.DayUseHoursLabel(),
		1, *stay.DayUseAmount, stay.ArrivalDate, dayUseKey(stay.ID), taxes)
	return err
}

func scheduledDayUse(ctx context.Context, prop *models.Property, stay models.Stay, posted map[string]bool) ([]FolioRow, numeric.Decimal, error) {
	key := dayUseKey(stay.ID)
	if !stay.IsDayUse() || stay.Status != models.StayConfirmed || posted[key] {
		return nil, numeric.Decimal{}, nil
	}
	taxes, err := TaxesForStay(ctx, prop, stay)
	if err != nil {
		return nil, numeric.Decimal{}, err
	}
	tax, err := access.CalculateTaxes(*stay.DayUseAmount, 1, taxes)
	if err != nil {
		return nil, numeric.Decimal{}, err
	}
	return scheduledChargeRows(key, stay.ArrivalDate, stay.DayUseHoursLabel(), tax), tax.Gross, nil
}

func previewDayUseMove(ctx context.Context, prop *models.Property, stay models.Stay) (UnitAssignmentPreview, error) {
	units, err := inventory.FreeDayUseUnits(ctx, prop.ID, stay.UnitTypeID, stay.ArrivalDate, *stay.DayUseStart, *stay.DayUseEnd, stay.ID)
	units = slices.DeleteFunc(units, func(u models.Unit) bool { return u.ID == *stay.UnitID })
	return UnitAssignmentPreview{FromNight: stay.ArrivalDate.String(), DayUseLabel: stay.DayUseHoursLabel(), FreeUnits: units}, err
}

func moveDayUseTx(ctx context.Context, prop *models.Property, actor *models.User, stay models.Stay, target models.Unit, reason string) (models.Stay, error) {
	if stay.Status != models.StayConfirmed && stay.Status != models.StayCheckedIn {
		return stay, ErrUnitAssignmentClosed
	}
	if stay.ArrivalDate.Before(prop.BusinessDate) {
		return stay, ErrNightInPast
	}
	if target.UnitTypeID != stay.UnitTypeID {
		return stay, inventory.ErrUnitNotAvailable
	}
	if target.ID == *stay.UnitID {
		return stay, ErrAssignmentUnchanged
	}
	if strings.TrimSpace(reason) == "" {
		return stay, ErrReasonRequired
	}
	if err := requireFreeDayUseUnit(ctx, prop.ID, stay.UnitTypeID, target.ID, stay.ArrivalDate, *stay.DayUseStart, *stay.DayUseEnd, stay.ID); err != nil {
		return stay, err
	}
	previous := *stay.UnitID
	stay.UnitID = &target.ID
	_, err := db.Exec(ctx, "update stays set unit_id = ?, updated_at = now() where property_id = ? and id = ?", target.ID, prop.ID, stay.ID)
	if err != nil {
		return stay, err
	}
	return stay, core.LogActivity(ctx, &prop.ID, actor, "reservation.unit_moved", "stay", stay.ID,
		map[string]any{"previous_unit_id": previous, "unit_id": target.ID, "reason": strings.TrimSpace(reason)})
}

func dayUseTimestamp(ctx context.Context, propertyID int64, day date.Date, minutes int) time.Time {
	return time.Date(day.Year, time.Month(day.Month), day.Day, minutes/60, minutes%60, 0, 0, core.PropertyLocation(ctx, propertyID))
}

func postPastStayArrivalTx(ctx context.Context, prop *models.Property, actor *models.User, stay models.Stay) (int, error) {
	if !stay.IsDayUse() {
		return PostMissedNightsTx(ctx, prop, actor, stay)
	}
	if err := postUndatedAddOns(ctx, prop, actor, stay); err != nil {
		return 0, err
	}
	if err := postDayUse(ctx, prop, actor, stay); err != nil {
		return 0, err
	}
	return 1, nil
}

func setDayUseVacated(stay *models.Stay, day date.Date, minutes int) {
	if day == stay.ArrivalDate && minutes < *stay.DayUseEnd {
		stay.DayUseVacated = new(max(*stay.DayUseStart, minutes/30*30))
	}
}
