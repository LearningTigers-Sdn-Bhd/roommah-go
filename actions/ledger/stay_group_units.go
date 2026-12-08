package ledger

import (
	"context"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/actions/inventory"
	"app/models"
)

var (
	ErrGroupArrivalPast     = errors.New("Arrival must be on or after the current business date.")
	ErrGroupStayOverride    = errors.New("Enter a non-negative total with up to two decimal places.")
	ErrGroupDiscountInvalid = errors.New("Select an active unit-only discount for this property.")
	ErrGroupClosed          = errors.New("This reservation is closed.")
	ErrGroupAddOneLine      = errors.New("Add one unit or bed at a time to an existing reservation. Book a whole dorm or several beds as a new reservation.")
)

func createGroupMember(ctx context.Context, prop *models.Property, actor *models.User, group models.StayGroup, guest models.Guest, input CreateStayInput) (models.Stay, error) {
	if err := validateGroupMember(ctx, prop, input); err != nil {
		return models.Stay{}, err
	}
	unitType, err := LockUnitType(ctx, prop.ID, input.UnitTypeID)
	if err != nil {
		return models.Stay{}, err
	}
	plan, err := FindActiveRatePlan(ctx, prop.ID, unitType.ID, input.RatePlanID)
	if err != nil {
		return models.Stay{}, err
	}
	if err := CheckStayRestrictions(ctx, plan.ID, unitType.ID, input); err != nil {
		return models.Stay{}, err
	}
	children := max(input.Children, len(input.ChildAges))
	var quote inventory.StayQuote
	if plan.IsPackage() {
		quote, err = inventory.QuotePackageStayWithParty(ctx, plan, unitType, input.ArrivalDate, input.DepartureDate,
			input.Adults, children, input.ChildAges, input.packageParty)
		if err == nil && input.OverrideTotal != nil && !plan.IsComplimentary {
			quote, err = spreadPackageOverrideQuote(ctx, plan, quote, *input.OverrideTotal, input.Adults+children)
		}
	} else {
		quote, err = inventory.QuoteStay(ctx, plan, unitType, input.ArrivalDate, input.DepartureDate, input.Adults, children, input.ChildAges...)
	}
	if err != nil {
		return models.Stay{}, err
	}
	var unitID *int64
	if unitType.IsBedType() {
		bedID, err := pickBedForStay(ctx, prop.ID, unitType.ID, input.BedID, input.ArrivalDate, input.DepartureDate)
		if err != nil {
			return models.Stay{}, err
		}
		input.BedID = bedID
	} else {
		unitID, err = pickUnitForStay(ctx, prop.ID, unitType.ID, input.UnitID, input.ArrivalDate, input.DepartureDate)
		if err != nil {
			return models.Stay{}, err
		}
		input.BedID = nil
	}
	input.StayGroupID = &group.ID
	input.Children = children
	stay, err := InsertStayAndNights(ctx, prop, actor, unitType, unitID, plan, guest, quote, input)
	if err != nil {
		return stay, err
	}
	return stay, saveStaffBookingAddOns(ctx, prop, actor, stay, input)
}

func validateGroupMember(ctx context.Context, prop *models.Property, input CreateStayInput) error {
	if input.ArrivalDate.IsZero() || !input.DepartureDate.After(input.ArrivalDate) {
		return inventory.ErrInvalidStayDates
	}
	if input.ArrivalDate.Before(core.PropertyToday(ctx, prop.ID)) {
		return ErrGroupArrivalPast
	}
	children := max(input.Children, len(input.ChildAges))
	if input.Adults < 1 && !(input.Adults == 0 && children == 1) {
		return inventory.ErrAdultsExceedUnitMax
	}
	if len(input.ChildAges) > 50 {
		return inventory.ErrChildAgesInvalid
	}
	if total := input.OverrideTotal; total != nil && (total.Sign() < 0 || !total.Equal(total.Round(2)) || total.Cmp(numeric.FromInt(10000000000)) >= 0) {
		return ErrGroupStayOverride
	}
	if input.DiscountID != nil {
		_, err := model.Query[models.Discount]().WhereEq("property_id", prop.ID).WhereEq("id", *input.DiscountID).
			WhereEq("active", true).WhereEq("scope", models.DiscountUnitOnly).First(ctx)
		if db.IsNotFound(err) {
			return ErrGroupDiscountInvalid
		}
		return err
	}
	return nil
}

func applyGroupNightOverride(night *models.StayNight, input CreateStayInput, i, nights int) {
	if input.OverrideTotal == nil {
		return
	}
	total := *input.OverrideTotal
	amount := total.Div(numeric.FromInt(int64(nights)), 2)
	if amount.Mul(numeric.FromInt(int64(nights))).Cmp(total) > 0 {
		amount = amount.Sub(numeric.MustParse("0.01"))
	}
	if i == nights-1 {
		amount = total.Sub(amount.Mul(numeric.FromInt(int64(nights - 1))))
	}
	night.Amount = amount
	night.OverrideAmount = &amount
	night.OverrideReason = core.TrimOptional(input.OverrideReason)
}
