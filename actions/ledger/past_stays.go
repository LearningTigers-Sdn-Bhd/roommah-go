package ledger

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/inventory"
	"app/models"
)

type PastStayMode string

const (
	PastModePast     PastStayMode = "past"
	PastModeMigrated PastStayMode = "migrated"
	PastModeOld      PastStayMode = "old"
)

type OldFolioMode string

const (
	OldFolioOneAmount      OldFolioMode = "one_amount"
	OldFolioCopyLineByLine OldFolioMode = "copy_line_by_line"
)

var (
	ErrPastStayReasonRequired   = errors.New("enter a reason for this stay")
	ErrPastStayUnitRequired     = errors.New("choose a unit for every past, migrated or old stay")
	ErrArrivalNotPast           = errors.New("arrival must be before the current business date; use a normal walk-in for today")
	ErrArrivalBeforeGoLive      = errors.New("this stay began before go-live; use Migrated stay instead")
	ErrArrivalNotBeforeGoLive   = errors.New("arrival must be before the property's go-live date; use Past stay instead")
	ErrDepartureNotAfterToday   = errors.New("a still-in-house stay must depart after the current business date")
	ErrDepartureAfterToday      = errors.New("an already-checked-out stay cannot depart after the current business date")
	ErrDepartureBeforeGoLive    = errors.New("the guest left before go-live; use Old stay instead")
	ErrDepartureNotBeforeGoLive = errors.New("this stay ends on or after go-live; use Migrated stay instead")
	ErrPastStayModeInvalid      = errors.New("choose past, migrated or old stay mode")
	ErrOldFolioModeInvalid      = errors.New("choose one_amount or copy_line_by_line for the old folio")
)

type PastStayInput struct {
	CreateStayInput
	Mode              PastStayMode
	AlreadyCheckedOut bool
	ArrivalTime       string
	DepartureTime     string
	Reason            string
	OldFolioMode      OldFolioMode
	OpeningAmount     *numeric.Decimal
	LegacyNumber      string
}

type PastStayResult struct {
	Stay   models.Stay
	Folio  models.Folio
	Posted int
}

// PostMissedNights posts every unposted night (and due scheduled add-on) of a stay with go_live <= date < business_date.
func PostMissedNights(ctx context.Context, prop *models.Property, actor *models.User, stayID int64) (int, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (int, error) {
		stay, err := LockStay(ctx, prop.ID, stayID)
		if err != nil {
			return 0, err
		}
		return PostMissedNightsTx(ctx, prop, actor, stay)
	})
}

// PostMissedNightsTx posts every unposted night (and due scheduled add-on) in [goLive, business_date) inside the caller's tx.
func PostMissedNightsTx(ctx context.Context, prop *models.Property, actor *models.User, stay models.Stay) (int, error) {
	if stay.Status == models.StayCancelled {
		return 0, ErrStayNotPostable
	}
	goLive, _, err := migrationWindow(ctx, prop)
	if err != nil {
		return 0, err
	}
	nights, err := db.Select[models.StayNight](ctx, `
		select sn.* from stay_nights sn
		where sn.stay_id = ? and sn.date >= ? and sn.date < ?
			and not exists (select 1 from folio_lines fl where fl.idempotency_key = 'night:' || sn.id)
		order by sn.date asc
	`, stay.ID, goLive, prop.BusinessDate)
	if err != nil {
		return 0, err
	}
	if len(nights) > 0 {
		if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
			return 0, err
		}
		target, err := nightlyChargeRoutingKey(ctx, prop.ID)
		if err != nil {
			return 0, err
		}
		folio, err := targetFolioForCharge(ctx, prop, stay, target)
		if err != nil {
			return 0, err
		}
		if folio.Status != models.FolioOpen {
			return 0, ErrFolioNotOpen
		}
		for _, night := range nights {
			if _, err := writeNightChargeLines(ctx, prop, actor, folio.ID, stay, night); err != nil {
				return 0, err
			}
		}
	}
	if err := postMissedScheduledAddOnsTx(ctx, prop, actor, stay, goLive); err != nil {
		return 0, err
	}
	return len(nights), nil
}

func postMissedScheduledAddOnsTx(ctx context.Context, prop *models.Property, actor *models.User, stay models.Stay, goLive date.Date) error {
	rows, err := db.Select[models.StayAddOn](ctx, `
		select * from stay_add_ons
		where stay_id = ? and folio_line_id is null and service_date is not null and service_date >= ? and service_date < ?
		order by service_date asc, id asc
	`, stay.ID, goLive, prop.BusinessDate)
	if err != nil || len(rows) == 0 {
		return err
	}
	if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
		return err
	}
	for _, row := range rows {
		if err := postStayAddOnLocked(ctx, prop, actor, stay, row); err != nil {
			return err
		}
	}
	return nil
}

func parseAsOfTimestamp(d date.Date, hhmm, fallback string) time.Time {
	t := strings.TrimSpace(hhmm)
	if t == "" {
		t = fallback
	}
	parsed, err := time.Parse("2006-01-02 15:04", d.String()+" "+t)
	if err != nil {
		parsed, _ = time.Parse("2006-01-02 15:04", d.String()+" "+fallback)
	}
	return parsed.UTC()
}

func createPastBookingTx(ctx context.Context, prop *models.Property, actor *models.User, input PastStayInput, goLiveForQuote *date.Date) (models.Stay, error) {
	if !input.DepartureDate.After(input.ArrivalDate) && input.StayType != models.StayDayUse {
		return models.Stay{}, inventory.ErrInvalidStayDates
	}
	if input.UnitID == nil {
		return models.Stay{}, ErrPastStayUnitRequired
	}
	unitType, err := LockUnitType(ctx, prop.ID, input.UnitTypeID)
	if err != nil {
		return models.Stay{}, err
	}
	if input.Adults < 1 || input.Adults > unitType.MaxAdults {
		return models.Stay{}, inventory.ErrAdultsExceedUnitMax
	}
	plan, err := FindActiveRatePlan(ctx, prop.ID, unitType.ID, input.RatePlanID)
	if err != nil {
		return models.Stay{}, err
	}
	if err := validateBookingSource(ctx, prop.ID, input.BookingSourceID, input.ExternalReference); err != nil {
		return models.Stay{}, err
	}
	quote, unitID, err := quotePastBooking(ctx, prop, plan, unitType, &input, goLiveForQuote)
	if err != nil {
		return models.Stay{}, err
	}

	guest, err := bookingGuest(ctx, prop, actor, input.CreateStayInput)
	if err != nil {
		return models.Stay{}, err
	}
	stay, err := InsertStayAndNights(ctx, prop, actor, unitType, unitID, plan, guest, quote, input.CreateStayInput)
	if err != nil {
		return models.Stay{}, err
	}
	if err := saveStaffBookingAddOns(ctx, prop, actor, stay, input.CreateStayInput); err != nil {
		return models.Stay{}, err
	}
	if input.CompanyID != nil {
		if err := updateStayCompanyTx(ctx, prop, actor, &stay, input.CompanyID, creditCreateBooking, input.CreditOverrideReason); err != nil {
			return models.Stay{}, err
		}
	}
	checkedInAt := parseAsOfTimestamp(input.ArrivalDate, input.ArrivalTime, "15:00")
	if stay.IsDayUse() {
		checkedInAt = dayUseTimestamp(ctx, prop.ID, stay.ArrivalDate, *stay.DayUseStart)
	}
	stay.Status = models.StayCheckedIn
	stay.CheckedInAt = &checkedInAt
	if err := model.Save(ctx, &stay); err != nil {
		return models.Stay{}, err
	}
	return stay, nil
}

func quotePastBooking(ctx context.Context, prop *models.Property, plan models.RatePlan, unitType models.UnitType, input *PastStayInput, goLiveForQuote *date.Date) (inventory.StayQuote, *int64, error) {
	if input.StayType == models.StayDayUse {
		input.StartTime = input.ArrivalTime
		block, err := prepareDayUse(ctx, prop, plan, input.CreateStayInput, input.DepartureTime, true)
		if err != nil {
			return inventory.StayQuote{}, nil, err
		}
		input.dayUse = &block
		return inventory.StayQuote{Total: block.amount}, input.UnitID, nil
	}
	pricingPlan := plan
	pricingPlan.IsComplimentary = freeStayKind(input.CreateStayInput, plan) != models.StayStandard
	quote, err := inventory.QuoteStayWithGoLive(ctx, pricingPlan, unitType, input.ArrivalDate, input.DepartureDate, goLiveForQuote, input.Adults, input.Children, input.ChildAges...)
	if err != nil {
		return inventory.StayQuote{}, nil, err
	}
	unitID, err := pickUnitForStay(ctx, prop.ID, unitType.ID, input.UnitID, input.ArrivalDate, input.DepartureDate)
	return quote, unitID, err
}
