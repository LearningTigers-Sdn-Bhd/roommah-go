package ledger

import (
	"context"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/actions/inventory"
	"app/models"
)

// CreatePastStay enters a stay that began on or after go-live and before today, checks it in asOf arrival,
// posts all missed nights before today, and optionally checks it out asOf departure leaving the folio open.
func CreatePastStay(ctx context.Context, prop *models.Property, actor *models.User, input PastStayInput) (PastStayResult, error) {
	if input.StayType == models.StayDayUse {
		if !input.AlreadyCheckedOut {
			return PastStayResult{}, ErrDayUsePastStatus
		}
		if input.ArrivalTime == "" || input.DepartureTime == "" {
			return PastStayResult{}, ErrDayUseEnd
		}
		input.DepartureDate = input.ArrivalDate
	}
	reason := strings.TrimSpace(input.Reason)
	if reason == "" {
		return PastStayResult{}, ErrPastStayReasonRequired
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (PastStayResult, error) {
		if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
			return PastStayResult{}, err
		}
		goLive, _, err := migrationWindow(ctx, prop)
		if err != nil {
			return PastStayResult{}, err
		}
		if !input.ArrivalDate.Before(prop.BusinessDate) {
			return PastStayResult{}, ErrArrivalNotPast
		}
		if input.ArrivalDate.Before(goLive) {
			return PastStayResult{}, ErrArrivalBeforeGoLive
		}
		if !input.AlreadyCheckedOut && !input.DepartureDate.After(prop.BusinessDate) {
			return PastStayResult{}, ErrDepartureNotAfterToday
		}
		if input.AlreadyCheckedOut && input.DepartureDate.After(prop.BusinessDate) {
			return PastStayResult{}, ErrDepartureAfterToday
		}

		stay, err := createPastBookingTx(ctx, prop, actor, input, nil)
		if err != nil {
			return PastStayResult{}, err
		}
		posted, err := postPastStayArrivalTx(ctx, prop, actor, stay)
		if err != nil {
			return PastStayResult{}, err
		}
		if input.AlreadyCheckedOut {
			checkedOutAt := parseAsOfTimestamp(input.DepartureDate, input.DepartureTime, "11:00")
			if stay.IsDayUse() {
				minutes, _ := inventory.ParseLocalClock(input.DepartureTime)
				checkedOutAt = dayUseTimestamp(ctx, prop.ID, stay.ArrivalDate, minutes)
			}
			stay.Status = models.StayCheckedOut
			stay.CheckedOutAt = &checkedOutAt
			if err := model.Save(ctx, &stay); err != nil {
				return PastStayResult{}, err
			}
		}
		folio, err := FindOrCreateFolio(ctx, prop, &stay)
		if err != nil {
			return PastStayResult{}, err
		}
		err = core.LogActivity(ctx, new(prop.ID), actor, "reservation.past_stay_created", "stay", stay.ID, map[string]any{
			"reason": reason, "stay_id": stay.ID, "checked_out": input.AlreadyCheckedOut, "business_date": prop.BusinessDate.String(),
		})
		return PastStayResult{Stay: stay, Folio: folio, Posted: posted}, err
	})
}

// CreateMigratedStay brings in a stay that began before go-live (still in house or departed on/after go-live)
// inside the migration window, posts only nights from go-live to yesterday, and applies One amount or prepares Old folio.
func CreateMigratedStay(ctx context.Context, prop *models.Property, actor *models.User, input PastStayInput) (PastStayResult, error) {
	if input.StayType == models.StayDayUse {
		return PastStayResult{}, ErrDayUseAction
	}
	reason := strings.TrimSpace(input.Reason)
	if reason == "" {
		return PastStayResult{}, ErrPastStayReasonRequired
	}
	oldMode := input.OldFolioMode
	if oldMode == "" {
		oldMode = OldFolioOneAmount
	}
	if oldMode != OldFolioOneAmount && oldMode != OldFolioCopyLineByLine {
		return PastStayResult{}, ErrOldFolioModeInvalid
	}
	if oldMode == OldFolioOneAmount && input.OpeningAmount != nil && !input.OpeningAmount.Equal(input.OpeningAmount.Round(2)) {
		return PastStayResult{}, ErrOpeningAmount
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (PastStayResult, error) {
		if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
			return PastStayResult{}, err
		}
		goLive, inWindow, err := migrationWindow(ctx, prop)
		if err != nil {
			return PastStayResult{}, err
		}
		if !inWindow {
			return PastStayResult{}, ErrMigrationWindowClosed
		}
		if err := validateMigratedDates(input, goLive, prop.BusinessDate); err != nil {
			return PastStayResult{}, err
		}
		stay, err := createPastBookingTx(ctx, prop, actor, input, &goLive)
		if err != nil {
			return PastStayResult{}, err
		}
		posted, err := PostMissedNightsTx(ctx, prop, actor, stay)
		if err != nil {
			return PastStayResult{}, err
		}
		if input.AlreadyCheckedOut {
			checkedOutAt := parseAsOfTimestamp(input.DepartureDate, input.DepartureTime, "11:00")
			stay.Status = models.StayCheckedOut
			stay.CheckedOutAt = &checkedOutAt
			if err := model.Save(ctx, &stay); err != nil {
				return PastStayResult{}, err
			}
		}
		folio, err := FindOrCreateFolio(ctx, prop, &stay)
		if err != nil {
			return PastStayResult{}, err
		}
		if oldMode == OldFolioOneAmount && input.OpeningAmount != nil && !input.OpeningAmount.IsZero() {
			if err := replaceOpeningLine(ctx, prop, actor, folio, input.OpeningAmount.Round(2), strings.TrimSpace(input.LegacyNumber), goLive); err != nil {
				return PastStayResult{}, err
			}
		}
		err = core.LogActivity(ctx, new(prop.ID), actor, "reservation.migrated_stay_created", "stay", stay.ID, map[string]any{
			"reason": reason, "stay_id": stay.ID, "old_folio": string(oldMode),
			"checked_out": input.AlreadyCheckedOut, "business_date": prop.BusinessDate.String(), "go_live_date": goLive.String(),
		})
		return PastStayResult{Stay: stay, Folio: folio, Posted: posted}, err
	})
}

func validateMigratedDates(input PastStayInput, goLive, businessDate date.Date) error {
	if !input.ArrivalDate.Before(goLive) {
		return ErrArrivalNotBeforeGoLive
	}
	if !input.AlreadyCheckedOut && !input.DepartureDate.After(businessDate) {
		return ErrDepartureNotAfterToday
	}
	if input.AlreadyCheckedOut && input.DepartureDate.After(businessDate) {
		return ErrDepartureAfterToday
	}
	if input.AlreadyCheckedOut && input.DepartureDate.Before(goLive) {
		return ErrDepartureBeforeGoLive
	}
	return nil
}

// CreateOldStay records a stay that began and ended before go-live for unit and guest history only,
// posting no folio lines and closing its folio at 0.00 without issuing an invoice number.
func CreateOldStay(ctx context.Context, prop *models.Property, actor *models.User, input PastStayInput) (PastStayResult, error) {
	if input.StayType == models.StayDayUse {
		return PastStayResult{}, ErrDayUseAction
	}
	reason := strings.TrimSpace(input.Reason)
	if reason == "" {
		return PastStayResult{}, ErrPastStayReasonRequired
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (PastStayResult, error) {
		if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
			return PastStayResult{}, err
		}
		goLive, inWindow, err := migrationWindow(ctx, prop)
		if err != nil {
			return PastStayResult{}, err
		}
		if !inWindow {
			return PastStayResult{}, ErrMigrationWindowClosed
		}
		if !input.ArrivalDate.Before(goLive) {
			return PastStayResult{}, ErrArrivalNotBeforeGoLive
		}
		if !input.DepartureDate.Before(goLive) {
			return PastStayResult{}, ErrDepartureNotBeforeGoLive
		}
		stay, err := createPastBookingTx(ctx, prop, actor, input, &goLive)
		if err != nil {
			return PastStayResult{}, err
		}
		checkedOutAt := parseAsOfTimestamp(input.DepartureDate, input.DepartureTime, "11:00")
		stay.Status = models.StayCheckedOut
		stay.CheckedOutAt = &checkedOutAt
		if err := model.Save(ctx, &stay); err != nil {
			return PastStayResult{}, err
		}
		folio, err := FindOrCreateFolio(ctx, prop, &stay)
		if err != nil {
			return PastStayResult{}, err
		}
		now := date.Now(ctx)
		folio.Status = models.FolioClosed
		folio.ClosedAt = &now
		folio.ClosedBy = actorID(actor)
		folio.InvoiceNumber = nil
		if err := model.Save(ctx, &folio); err != nil {
			return PastStayResult{}, err
		}
		err = core.LogActivity(ctx, new(prop.ID), actor, "reservation.old_stay_created", "stay", stay.ID, map[string]any{
			"reason": reason, "stay_id": stay.ID, "business_date": prop.BusinessDate.String(), "go_live_date": goLive.String(),
		})
		return PastStayResult{Stay: stay, Folio: folio, Posted: 0}, err
	})
}

// MigrationWindowInfo exposes go-live date and whether the migration window is currently open for handlers.
func MigrationWindowInfo(ctx context.Context, prop *models.Property) (date.Date, bool, error) {
	return migrationWindow(ctx, prop)
}

// ParseOptionalSignedAmount parses an empty string as nil and a signed 2-decimal number as *numeric.Decimal.
func ParseOptionalSignedAmount(raw string) (*numeric.Decimal, error) {
	clean := strings.TrimSpace(raw)
	if clean == "" {
		return nil, nil
	}
	amt, err := numeric.Parse(clean)
	if err != nil || !amt.Equal(amt.Round(2)) {
		return nil, ErrOpeningAmount
	}
	return new(amt.Round(2)), nil
}
