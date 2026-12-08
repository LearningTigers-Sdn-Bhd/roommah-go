package ledger

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/inventory"
	"app/models"
)

var (
	ErrWholeUnitNotFound = errors.New("Pick a dorm of this unit type.")
	ErrWholeUnitNotFree  = errors.New("A whole dorm can be booked only when every bed is free on every night. Pick another dorm or other dates.")
	ErrBedUnitFull       = errors.New("A dorm bed holds one guest only.")
	ErrBedCountInvalid   = fmt.Errorf("Book between 1 and %d beds on one line.", inventory.MaxGeneratedBeds)
)

func validBedCount(beds int) bool {
	return beds >= 0 && beds <= inventory.MaxGeneratedBeds
}

type BookingLineQuoteInput struct {
	UnitTypeID    int64
	RatePlanID    int64
	ArrivalDate   date.Date
	DepartureDate date.Date
	Adults        int
	Children      int
	ChildAges     []int
	Beds          int
	WholeUnit     bool
	OverrideTotal *numeric.Decimal
}

type BookingLineQuote struct {
	UnitTotal string `json:"unitTotal"`
	LineTotal string `json:"lineTotal"`
}

// AllocateAmountFloorToFirst splits a 2dp total across parts, placing extra cents on the first parts
// (e.g. RM 200.00 over 3 -> 66.67, 66.67, 66.66; RM 100.00 over 3 -> 33.34, 33.33, 33.33).
func AllocateAmountFloorToFirst(total numeric.Decimal, parts int) []numeric.Decimal {
	if parts < 1 {
		return nil
	}
	cents := decimalToCents(total)
	base := cents / int64(parts)
	rem := cents % int64(parts)
	out := make([]numeric.Decimal, parts)
	for i := range parts {
		c := base
		if int64(i) < rem {
			c++
		}
		out[i] = centsToDecimal(c)
	}
	return out
}

func decimalToCents(d numeric.Decimal) int64 {
	s := d.Mul(numeric.FromInt(100)).Round(0).String()
	v, _ := strconv.ParseInt(s, 10, 64)
	return v
}

func centsToDecimal(cents int64) numeric.Decimal {
	sign := ""
	if cents < 0 {
		sign = "-"
		cents = -cents
	}
	return numeric.MustParse(fmt.Sprintf("%s%d.%02d", sign, cents/100, cents%100))
}

func QuoteBookingLine(ctx context.Context, prop *models.Property, input BookingLineQuoteInput) (BookingLineQuote, error) {
	ut, err := model.Query[models.UnitType]().WhereEq("property_id", prop.ID).WhereEq("id", input.UnitTypeID).WhereNull("archived_at").First(ctx)
	if err != nil {
		return BookingLineQuote{}, err
	}
	plan, err := FindActiveRatePlan(ctx, prop.ID, ut.ID, input.RatePlanID)
	if err != nil {
		return BookingLineQuote{}, err
	}
	if plan.PricingBasis == models.PricingDayUse {
		return BookingLineQuote{}, inventory.ErrDayUsePlan
	}
	if !validBedCount(input.Beds) {
		return BookingLineQuote{}, ErrBedCountInvalid
	}
	beds := max(1, input.Beds)
	if input.WholeUnit && input.OverrideTotal != nil {
		override := input.OverrideTotal.Round(2)
		parts := AllocateAmountFloorToFirst(override, beds)
		return BookingLineQuote{UnitTotal: parts[0].String(), LineTotal: override.String()}, nil
	}
	if ut.IsBedType() && plan.PricingBasis == models.PricingPerBed {
		unitQuote, err := inventory.QuoteBeds(ctx, plan, ut, input.ArrivalDate, input.DepartureDate, 1)
		if err != nil {
			return BookingLineQuote{}, err
		}
		lineQuote, err := inventory.QuoteBeds(ctx, plan, ut, input.ArrivalDate, input.DepartureDate, beds)
		if err != nil {
			return BookingLineQuote{}, err
		}
		return BookingLineQuote{UnitTotal: unitQuote.Total.Round(2).String(), LineTotal: lineQuote.Total.Round(2).String()}, nil
	}
	quote, err := inventory.QuoteStay(ctx, plan, ut, input.ArrivalDate, input.DepartureDate, input.Adults, input.Children, input.ChildAges...)
	if err != nil {
		return BookingLineQuote{}, err
	}
	return BookingLineQuote{UnitTotal: quote.Total.Round(2).String(), LineTotal: quote.Total.Round(2).String()}, nil
}

func pickStayAssignmentTx(ctx context.Context, propertyID int64, unitType models.UnitType, input *CreateStayInput) (*int64, error) {
	if unitType.IsBedType() {
		bedID, err := pickBedForStay(ctx, propertyID, unitType.ID, input.BedID, input.ArrivalDate, input.DepartureDate)
		if err != nil {
			return nil, err
		}
		input.BedID = bedID
		return nil, nil
	}
	unitID, err := pickUnitForStay(ctx, propertyID, unitType.ID, input.UnitID, input.ArrivalDate, input.DepartureDate)
	if err != nil {
		return nil, err
	}
	input.BedID = nil
	return unitID, nil
}

func pickBedForStay(ctx context.Context, propertyID, unitTypeID int64, requested *int64, arrival, departure date.Date) (*int64, error) {
	if requested != nil {
		ok, err := db.SelectOne[bool](ctx, `
			select exists(
				select 1 from beds b
				join units u on u.id = b.unit_id
				where b.id = ? and u.property_id = ? and u.unit_type_id = ?
					and u.status = 'available' and u.archived_at is null and b.archived_at is null
			)
		`, *requested, propertyID, unitTypeID)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, inventory.ErrBedNotAvailable
		}
		free, err := inventory.IsBedFree(ctx, propertyID, *requested, arrival, departure)
		if err != nil {
			return nil, err
		}
		if !free {
			return nil, inventory.ErrBedNotAvailable
		}
		return new(*requested), nil
	}
	avail, err := inventory.UnitTypeAvailability(ctx, propertyID, []int64{unitTypeID}, arrival, departure)
	if err != nil {
		return nil, err
	}
	if inventory.AvailableForStay(avail[unitTypeID]) <= 0 {
		return nil, inventory.ErrNoAvailability
	}
	autoOn, err := autoAssignUnitsEnabled(ctx, propertyID)
	if err != nil || !autoOn {
		return nil, err
	}
	freeBeds, err := inventory.FreeBedsInAutoAssignOrder(ctx, propertyID, unitTypeID, 0, arrival, departure)
	if err != nil || len(freeBeds) == 0 {
		return nil, err
	}
	return new(freeBeds[0].ID), nil
}

func expandGroupUnitInputsTx(ctx context.Context, prop *models.Property, raw []CreateStayInput) ([]CreateStayInput, error) {
	out := make([]CreateStayInput, 0, len(raw))
	for i, item := range raw {
		expanded, err := expandSingleGroupLineTx(ctx, prop, item)
		if err != nil {
			return nil, &GroupUnitError{Index: i, Err: err}
		}
		out = append(out, expanded...)
	}
	return out, nil
}

func expandSingleGroupLineTx(ctx context.Context, prop *models.Property, item CreateStayInput) ([]CreateStayInput, error) {
	if !validBedCount(item.Beds) {
		return nil, ErrBedCountInvalid
	}
	if item.WholeUnitID != nil {
		return expandWholeDormLineTx(ctx, prop, item)
	}
	if item.Beds > 1 {
		return expandMultiBedLine(item), nil
	}
	if item.BedID == nil && len(item.BedIDs) == 1 {
		item.BedID = new(item.BedIDs[0])
	}
	return []CreateStayInput{item}, nil
}

func expandWholeDormLineTx(ctx context.Context, prop *models.Property, item CreateStayInput) ([]CreateStayInput, error) {
	ut, err := model.Query[models.UnitType]().WhereEq("property_id", prop.ID).WhereEq("id", item.UnitTypeID).WhereNull("archived_at").First(ctx)
	if db.IsNotFound(err) || (err == nil && !ut.IsBedType()) {
		return nil, ErrWholeUnitNotFound
	}
	if err != nil {
		return nil, err
	}
	dorm, err := db.SelectOne[models.Unit](ctx, `
		select * from units
		where id = ? and property_id = ? and unit_type_id = ? and status = 'available' and archived_at is null
		for update
	`, *item.WholeUnitID, prop.ID, ut.ID)
	if db.IsNotFound(err) {
		return nil, ErrWholeUnitNotFound
	}
	if err != nil {
		return nil, err
	}
	beds, err := db.Select[models.Bed](ctx, `
		select * from beds where unit_id = ? and archived_at is null order by position asc, id asc
	`, dorm.ID)
	if err != nil {
		return nil, err
	}
	if len(beds) == 0 {
		return nil, ErrWholeUnitNotFree
	}
	for _, b := range beds {
		free, err := inventory.IsBedFree(ctx, prop.ID, b.ID, item.ArrivalDate, item.DepartureDate)
		if err != nil {
			return nil, err
		}
		if !free {
			return nil, ErrWholeUnitNotFree
		}
	}
	var splits []numeric.Decimal
	if item.OverrideTotal != nil {
		splits = AllocateAmountFloorToFirst(*item.OverrideTotal, len(beds))
	}
	out := make([]CreateStayInput, len(beds))
	for i, b := range beds {
		unitItem := item
		unitItem.Beds = 1
		unitItem.BedIDs = nil
		unitItem.BedID = new(b.ID)
		unitItem.WholeUnitID = new(dorm.ID)
		unitItem.Adults = 1
		unitItem.Children = 0
		unitItem.ChildAges = nil
		if splits != nil {
			unitItem.OverrideTotal = new(splits[i])
		}
		out[i] = unitItem
	}
	return out, nil
}

func expandMultiBedLine(item CreateStayInput) []CreateStayInput {
	count := item.Beds
	var splits []numeric.Decimal
	if item.OverrideTotal != nil {
		splits = AllocateAmountFloorToFirst(*item.OverrideTotal, count)
	}
	out := make([]CreateStayInput, count)
	for i := range count {
		unitItem := item
		unitItem.Beds = 1
		unitItem.BedIDs = nil
		unitItem.BedID = nil
		if i < len(item.BedIDs) && item.BedIDs[i] > 0 {
			unitItem.BedID = new(item.BedIDs[i])
		}
		unitItem.Adults = 1
		unitItem.Children = 0
		unitItem.ChildAges = nil
		if splits != nil {
			unitItem.OverrideTotal = new(splits[i])
		}
		out[i] = unitItem
	}
	return out
}
