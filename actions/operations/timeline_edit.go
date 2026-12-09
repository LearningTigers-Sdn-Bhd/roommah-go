package operations

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/actions/inventory"
	"app/actions/ledger"
	"app/events"
	"app/models"
)

var (
	ErrStayNotEditable      = errors.New("only confirmed or checked-in stays can be moved or resized on the timeline")
	ErrArrivalLocked        = errors.New("a checked-in stay cannot change its arrival date")
	ErrTimelineDateInPast   = errors.New("stay dates cannot be moved before the current business date")
	ErrPostedNightImmutable = errors.New("cannot remove a night that already has a posted folio charge")
	ErrTimelineTypeLocked   = errors.New("cannot change unit type after nightly charges have been posted")
)

type TimelineEditInput struct {
	UnitID                    int64
	ArrivalDate               date.Date
	DepartureDate             date.Date
	Reason                    *string
	AllowRestrictionOverride  bool
	RestrictionOverrideReason *string
}

type TimelinePreview struct {
	Available     bool                             `json:"available"`
	UnitID        int64                            `json:"unitId"`
	UnitName      string                           `json:"unitName"`
	UnitTypeName  string                           `json:"unitTypeName"`
	OldArrival    string                           `json:"oldArrival"`
	OldDeparture  string                           `json:"oldDeparture"`
	NewArrival    string                           `json:"newArrival"`
	NewDeparture  string                           `json:"newDeparture"`
	AddedNights   int                              `json:"addedNights"`
	RemovedNights int                              `json:"removedNights"`
	OldTotal      string                           `json:"oldTotal"`
	NewTotal      string                           `json:"newTotal"`
	PriceDelta    string                           `json:"priceDelta"`
	Restricted    bool                             `json:"restricted"`
	Restrictions  []inventory.RestrictionViolation `json:"restrictions"`
	Error         string                           `json:"error,omitempty"`
}

type timelinePlan struct {
	stay          models.Stay
	targetUnit    models.Unit
	targetType    models.UnitType
	plan          models.RatePlan
	existing      map[date.Date]models.StayNight
	kept          []models.StayNight
	removed       []models.StayNight
	added         []inventory.QuotedNight
	packageNights []ledger.PackageDateNight
	replaceAll    bool
	restrictions  []inventory.RestrictionViolation
	oldTotal      numeric.Decimal
	newTotal      numeric.Decimal
	datesChanged  bool
	unitChanged   bool
}

func PreviewStayTimeline(ctx context.Context, prop *models.Property, stayID int64, input TimelineEditInput) (TimelinePreview, error) {
	stay, err := model.Query[models.Stay]().WhereEq("id", stayID).WhereEq("property_id", prop.ID).First(ctx)
	if err != nil {
		return TimelinePreview{}, err
	}
	targetUnit, err := model.Query[models.Unit]().WhereEq("id", input.UnitID).WhereEq("property_id", prop.ID).First(ctx)
	if err != nil {
		return TimelinePreview{}, err
	}

	tp, err := evaluateTimelinePlan(ctx, prop, stay, targetUnit, input)
	if err != nil {
		return TimelinePreview{
			Available: false, UnitID: targetUnit.ID, UnitName: targetUnit.Name,
			OldArrival: stay.ArrivalDate.String(), OldDeparture: stay.DepartureDate.String(),
			NewArrival: input.ArrivalDate.String(), NewDeparture: input.DepartureDate.String(),
			Error: err.Error(),
		}, nil
	}

	return TimelinePreview{
		Available: true, UnitID: tp.targetUnit.ID, UnitName: tp.targetUnit.Name, UnitTypeName: tp.targetType.Name,
		OldArrival: stay.ArrivalDate.String(), OldDeparture: stay.DepartureDate.String(),
		NewArrival: input.ArrivalDate.String(), NewDeparture: input.DepartureDate.String(),
		AddedNights: len(tp.added), RemovedNights: len(tp.removed),
		OldTotal: tp.oldTotal.String(), NewTotal: tp.newTotal.String(),
		PriceDelta:   tp.newTotal.Sub(tp.oldTotal).Round(2).String(),
		Restricted:   len(tp.restrictions) > 0,
		Restrictions: tp.restrictions,
	}, nil
}

func UpdateStayTimeline(ctx context.Context, prop *models.Property, actor *models.User, stayID int64, input TimelineEditInput) (models.Stay, error) {
	var oldTypeID int64
	var oldArr, oldDep date.Date
	updated, err := db.TransactionValue(ctx, func(ctx context.Context) (models.Stay, error) {
		stay, err := ledger.LockStay(ctx, prop.ID, stayID)
		if err != nil {
			return models.Stay{}, err
		}
		targetUnit, err := model.Query[models.Unit]().WhereEq("id", input.UnitID).WhereEq("property_id", prop.ID).First(ctx)
		if err != nil {
			return models.Stay{}, err
		}
		if err := lockTimelineUnitTypes(ctx, prop.ID, stay.UnitTypeID, targetUnit.UnitTypeID); err != nil {
			return models.Stay{}, err
		}

		tp, err := evaluateTimelinePlan(ctx, prop, stay, targetUnit, input)
		if err != nil {
			return models.Stay{}, err
		}
		if len(tp.restrictions) > 0 && (!input.AllowRestrictionOverride || core.TrimOptional(input.RestrictionOverrideReason) == nil) {
			return models.Stay{}, inventory.ErrRestrictionBlocked
		}

		if err := applyTimelineNightChanges(ctx, tp); err != nil {
			return models.Stay{}, err
		}
		if err := ledger.SyncStayAddOnDatesTx(ctx, prop, stay, input.ArrivalDate, input.DepartureDate); err != nil {
			return models.Stay{}, err
		}

		oldTypeID, oldArr, oldDep = stay.UnitTypeID, stay.ArrivalDate, stay.DepartureDate
		stay.UnitID = new(targetUnit.ID)
		stay.Overbooked = false
		stay.UnitTypeID = targetUnit.UnitTypeID
		stay.ArrivalDate = input.ArrivalDate
		stay.DepartureDate = input.DepartureDate
		if len(tp.restrictions) > 0 && core.TrimOptional(input.RestrictionOverrideReason) != nil {
			stay.RestrictionOverrideReason = core.TrimOptional(input.RestrictionOverrideReason)
		}
		if err := model.Save(ctx, &stay); err != nil {
			return models.Stay{}, err
		}

		return stay, recordTimelineChange(ctx, prop, actor, stay, tp, input.Reason)
	})
	if err != nil {
		return models.Stay{}, err
	}
	_ = event.Dispatch(ctx, events.ChannelARIDirty{
		PropertyID: prop.ID, UnitTypeID: oldTypeID, Kind: models.ARIKindAvailability,
		From: oldArr, To: oldDep.AddDays(-1),
	})
	_ = event.Dispatch(ctx, events.ChannelARIDirty{
		PropertyID: prop.ID, UnitTypeID: updated.UnitTypeID, Kind: models.ARIKindAvailability,
		From: updated.ArrivalDate, To: updated.DepartureDate.AddDays(-1),
	})
	_ = event.Dispatch(ctx, events.StayPasscodeSyncNeeded{PropertyID: prop.ID, StayID: updated.ID})
	return updated, nil
}

func recordTimelineChange(ctx context.Context, prop *models.Property, actor *models.User, stay models.Stay, plan timelinePlan, reason *string) error {
	if plan.datesChanged || plan.unitChanged {
		if err := ledger.RecordBookingWebhook(ctx, prop, stay, models.WebhookBookingUpdated); err != nil {
			return err
		}
	}
	return core.LogActivity(ctx, new(prop.ID), actor, "reservation.timeline_updated", "stay", stay.ID, map[string]any{
		"old_unit_id": plan.stay.UnitID, "new_unit_id": stay.UnitID,
		"old_arrival": plan.stay.ArrivalDate.String(), "new_arrival": stay.ArrivalDate.String(),
		"old_departure": plan.stay.DepartureDate.String(), "new_departure": stay.DepartureDate.String(),
		"added_nights": len(plan.added), "removed_nights": len(plan.removed),
		"old_total": plan.oldTotal.String(), "new_total": plan.newTotal.String(),
		"reason": strings.TrimSpace(core.DerefString(reason)),
	})
}

func lockTimelineUnitTypes(ctx context.Context, propertyID, typeA, typeB int64) error {
	if typeA == typeB {
		_, err := ledger.LockUnitType(ctx, propertyID, typeA)
		return err
	}
	first, second := min(typeA, typeB), max(typeA, typeB)
	if _, err := ledger.LockUnitType(ctx, propertyID, first); err != nil {
		return err
	}
	_, err := ledger.LockUnitType(ctx, propertyID, second)
	return err
}

func evaluateTimelinePlan(ctx context.Context, prop *models.Property, stay models.Stay, targetUnit models.Unit, input TimelineEditInput) (timelinePlan, error) {
	if err := validateTimelineStateAndDates(prop, stay, targetUnit, input); err != nil {
		return timelinePlan{}, err
	}

	targetType, err := model.Query[models.UnitType]().WhereEq("id", targetUnit.UnitTypeID).WhereEq("property_id", prop.ID).WhereNull("archived_at").First(ctx)
	if err != nil {
		return timelinePlan{}, inventory.ErrUnitNotAvailable
	}
	if stay.Adults > targetType.MaxAdults {
		return timelinePlan{}, inventory.ErrAdultsExceedUnitMax
	}

	plan, err := ledger.FindActiveRatePlan(ctx, prop.ID, targetType.ID, stay.RatePlanID)
	if err != nil {
		return timelinePlan{}, err
	}

	free, err := inventory.IsUnitFreeExcludingStay(ctx, prop.ID, targetUnit.ID, stay.ID, input.ArrivalDate, input.DepartureDate)
	if err != nil {
		return timelinePlan{}, err
	}
	if !free {
		return timelinePlan{}, inventory.ErrUnitNotAvailable
	}

	nights, err := model.Query[models.StayNight]().WhereEq("stay_id", stay.ID).OrderBy("date").Get(ctx)
	if err != nil {
		return timelinePlan{}, err
	}

	if stay.FreeStayKind == models.StayOwnerUse {
		if err := ledger.ValidateStayOwner(ctx, prop.ID, new(targetUnit.ID), stay.OwnerUseOwnerID, input.ArrivalDate, input.DepartureDate); err != nil {
			return timelinePlan{}, err
		}
	}
	return buildTimelineDiff(ctx, stay, targetUnit, targetType, plan, nights, input)
}

func validateTimelineStateAndDates(prop *models.Property, stay models.Stay, targetUnit models.Unit, input TimelineEditInput) error {
	if stay.IsDayUse() || (stay.Status != models.StayConfirmed && stay.Status != models.StayCheckedIn) {
		return ErrStayNotEditable
	}
	if !input.DepartureDate.After(input.ArrivalDate) {
		return inventory.ErrInvalidStayDates
	}
	if targetUnit.Status != models.UnitAvailable || targetUnit.IsArchived() {
		return inventory.ErrUnitNotAvailable
	}
	if stay.Status == models.StayCheckedIn {
		if input.ArrivalDate != stay.ArrivalDate {
			return ErrArrivalLocked
		}
		if input.DepartureDate.Before(prop.BusinessDate) {
			return ErrTimelineDateInPast
		}
		return nil
	}
	if input.ArrivalDate != stay.ArrivalDate && input.ArrivalDate.Before(prop.BusinessDate) {
		return ErrTimelineDateInPast
	}
	if input.DepartureDate != stay.DepartureDate && input.DepartureDate.Before(prop.BusinessDate.AddDays(1)) {
		return ErrTimelineDateInPast
	}
	return nil
}

func buildTimelineDiff(
	ctx context.Context,
	stay models.Stay,
	targetUnit models.Unit,
	targetType models.UnitType,
	plan models.RatePlan,
	nights []models.StayNight,
	input TimelineEditInput,
) (timelinePlan, error) {
	existing, oldTotal, anyPosted, err := inspectExistingStayNights(ctx, nights, input.ArrivalDate, input.DepartureDate)
	if err != nil {
		return timelinePlan{}, err
	}
	if targetUnit.UnitTypeID != stay.UnitTypeID && anyPosted {
		return timelinePlan{}, ErrTimelineTypeLocked
	}

	tp := timelinePlan{
		stay: stay, targetUnit: targetUnit, targetType: targetType, plan: plan,
		existing: existing, oldTotal: oldTotal,
		datesChanged: input.ArrivalDate != stay.ArrivalDate || input.DepartureDate != stay.DepartureDate,
		unitChanged:  stay.UnitID == nil || targetUnit.ID != *stay.UnitID,
	}
	if plan.IsPackage() && tp.datesChanged {
		return buildPackageTimelineDiff(ctx, tp, nights, input)
	}
	addedDates := partitionTimelineNights(&tp, nights, input.ArrivalDate, input.DepartureDate)

	if len(addedDates) > 0 {
		added, err := quoteAddedTimelineNights(ctx, plan, targetType, stay, input, addedDates)
		if err != nil {
			return timelinePlan{}, err
		}
		tp.added = added
	}
	if tp.datesChanged {
		violations, err := inventory.CheckRestrictions(ctx, plan.ID, targetType.ID, input.ArrivalDate, input.DepartureDate)
		if err != nil {
			return timelinePlan{}, err
		}
		tp.restrictions = violations
	}

	tp.newTotal = sumTimelineTotal(tp.kept, tp.added)
	return tp, nil
}

func inspectExistingStayNights(ctx context.Context, nights []models.StayNight, newArr, newDep date.Date) (map[date.Date]models.StayNight, numeric.Decimal, bool, error) {
	existing := make(map[date.Date]models.StayNight, len(nights))
	oldTotal := numeric.MustParse("0.00")
	anyPosted := false
	for _, n := range nights {
		existing[n.Date] = n
		oldTotal = oldTotal.Add(n.Amount).Round(2)
		posted, err := ledger.IsNightPosted(ctx, n.ID)
		if err != nil {
			return nil, numeric.Decimal{}, false, err
		}
		if posted {
			anyPosted = true
			if n.Date.Before(newArr) || !n.Date.Before(newDep) {
				return nil, numeric.Decimal{}, false, ErrPostedNightImmutable
			}
		}
	}
	return existing, oldTotal, anyPosted, nil
}

func partitionTimelineNights(tp *timelinePlan, nights []models.StayNight, newArr, newDep date.Date) []date.Date {
	var addedDates []date.Date
	for d := newArr; d.Before(newDep); d = d.AddDays(1) {
		if n, ok := tp.existing[d]; ok {
			tp.kept = append(tp.kept, n)
		} else {
			addedDates = append(addedDates, d)
		}
	}
	for _, n := range nights {
		if n.Date.Before(newArr) || !n.Date.Before(newDep) {
			tp.removed = append(tp.removed, n)
		}
	}
	return addedDates
}

func quoteAddedTimelineNights(ctx context.Context, plan models.RatePlan, targetType models.UnitType, stay models.Stay, input TimelineEditInput, addedDates []date.Date) ([]inventory.QuotedNight, error) {
	plan.IsComplimentary = stay.IsFree()
	ages, err := ledger.StayChildAges(ctx, stay.PropertyID, stay.ID)
	if err != nil {
		return nil, err
	}
	quote, err := inventory.QuoteStay(ctx, plan, targetType, input.ArrivalDate, input.DepartureDate, stay.Adults, stay.Children, ages...)
	if err != nil {
		return nil, err
	}
	quotedByDate := make(map[date.Date]inventory.QuotedNight, len(quote.Nights))
	for _, qn := range quote.Nights {
		quotedByDate[qn.Date] = qn
	}
	added := make([]inventory.QuotedNight, 0, len(addedDates))
	for _, d := range addedDates {
		added = append(added, quotedByDate[d])
	}
	return added, nil
}

func applyTimelineNightChanges(ctx context.Context, tp timelinePlan) error {
	if tp.unitChanged {
		if err := ledger.EnsureNoLinkedStayExpenses(ctx, tp.stay.PropertyID, tp.stay.ID); err != nil {
			return err
		}
	}
	for _, n := range tp.removed {
		if _, err := db.Exec(ctx, "delete from stay_nights where id = ? and stay_id = ?", n.ID, tp.stay.ID); err != nil {
			return err
		}
	}
	if tp.unitChanged {
		for _, n := range tp.kept {
			if _, err := db.Exec(ctx, "update stay_nights set unit_id = ? where id = ?", tp.targetUnit.ID, n.ID); err != nil {
				return err
			}
		}
	}
	for _, qn := range tp.added {
		night := models.StayNight{
			StayID: tp.stay.ID, Date: qn.Date, UnitID: new(tp.targetUnit.ID), RatePlanID: tp.plan.ID,
			BaseAmount: qn.BaseAmount, ExtraAmount: qn.ExtraAmount,
			SupplementAmount: qn.SupplementAmount, DiscountAmount: qn.DiscountAmount, Amount: qn.Amount,
		}
		if err := model.Create(ctx, &night); err != nil {
			return err
		}
	}
	return createTimelinePackageNights(ctx, tp)
}
