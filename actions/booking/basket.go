package booking

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/inventory"
	"app/actions/ledger"
	"app/models"
)

const maxBookingUnits = 50

var ErrBookingBasket = errors.New("Select between 1 and 50 units, with valid guest counts for each unit.")

type BookingSelection struct {
	UnitTypeID int64 `json:"unit_type_id"`
	RatePlanID int64 `json:"rate_plan_id"`
	Adults     int   `json:"adults"`
	Children   int   `json:"children"`
}

type bookingBasketUnit struct {
	BookingSelection
	UnitID int64
}

func QuoteBookingBasket(ctx context.Context, prop *models.Property, settings models.BookingWebsiteSetting, search BookingSearch, selections []BookingSelection) (BookingQuote, error) {
	search.Adults, search.Children = 1, 0
	if err := ValidateBookingSearch(ctx, prop, search); err != nil {
		return BookingQuote{}, err
	}
	units := make([]bookingBasketUnit, len(selections))
	for i, selection := range selections {
		units[i].BookingSelection = selection
	}
	quote, _, err := priceBookingBasket(ctx, prop, settings, search, units, 0)
	return quote, err
}

func priceBookingBasket(ctx context.Context, prop *models.Property, settings models.BookingWebsiteSetting, search BookingSearch, requested []bookingBasketUnit, holdID int64) (BookingQuote, []bookingBasketUnit, error) {
	if len(requested) == 0 || len(requested) > maxBookingUnits {
		return BookingQuote{}, nil, ErrBookingBasket
	}
	allocated, err := assignBookingBasket(ctx, prop, search, requested, holdID)
	if err != nil {
		return BookingQuote{}, nil, err
	}
	quotes := make([]BookingQuote, len(allocated))
	for i, item := range allocated {
		kind, err := model.Query[models.UnitType]().WhereEq("property_id", prop.ID).WhereEq("id", item.UnitTypeID).WhereNull("archived_at").First(ctx)
		if err != nil {
			return BookingQuote{}, nil, err
		}
		lineSearch := search
		lineSearch.Adults, lineSearch.Children = item.Adults, item.Children
		if item.Adults < 1 || item.Adults > 50 || item.Children < 0 || item.Children > 50 {
			return BookingQuote{}, nil, ErrBookingParty
		}
		quotes[i], err = priceBooking(ctx, prop, settings, lineSearch, kind, item.RatePlanID)
		if err != nil {
			return BookingQuote{}, nil, err
		}
	}
	return totalBookingBasket(quotes, allocated, settings.DepositPercent), allocated, nil
}

func assignBookingBasket(ctx context.Context, prop *models.Property, search BookingSearch, requested []bookingBasketUnit, holdID int64) ([]bookingBasketUnit, error) {
	allocated := slices.Clone(requested)
	freeByType := make(map[int64][]models.Unit)
	used := make(map[int64]bool, len(requested))
	for i, item := range requested {
		available, loaded := freeByType[item.UnitTypeID]
		if !loaded {
			var err error
			available, err = inventory.FreeUnitsExcludingHold(ctx, prop.ID, item.UnitTypeID, search.Arrival, search.Departure, holdID)
			if err != nil {
				return nil, err
			}
			freeByType[item.UnitTypeID] = available
		}
		remaining := slices.DeleteFunc(slices.Clone(available), func(unit models.Unit) bool { return used[unit.ID] })
		id := inventory.ChooseBookingUnit(remaining, item.UnitID)
		if id == nil {
			return nil, inventory.ErrNoAvailability
		}
		used[*id], allocated[i].UnitID = true, *id
	}
	return allocated, nil
}

func lockBookingTypes(ctx context.Context, propertyID int64, units []bookingBasketUnit, allowArchived bool) error {
	ids := make([]int64, len(units))
	for i, unit := range units {
		ids[i] = unit.UnitTypeID
	}
	slices.Sort(ids)
	for _, id := range slices.Compact(ids) {
		if allowArchived {
			if _, err := db.SelectOne[int64](ctx, "select id from unit_types where property_id = ? and id = ? for update", propertyID, id); err != nil {
				return err
			}
			continue
		}
		if _, err := ledger.LockUnitType(ctx, propertyID, id); err != nil {
			if db.IsNotFound(err) {
				return ErrBookingPlan
			}
			return err
		}
	}
	return nil
}

func totalBookingBasket(lines []BookingQuote, units []bookingBasketUnit, depositRate numeric.Decimal) BookingQuote {
	if len(lines) == 1 {
		return lines[0]
	}
	out := BookingQuote{
		Cancellation: lines[0].Cancellation,
		Currency:     lines[0].Currency, CancellationDays: lines[0].CancellationDays,
		CancellationPercent: lines[0].CancellationPercent, Lines: lines,
	}
	var fingerprint string
	for i, line := range lines {
		out.Subtotal = out.Subtotal.Add(line.Subtotal)
		out.Total = out.Total.Add(line.Total)
		out.AtProperty = out.AtProperty.Add(line.AtProperty)
		deposited := out.Total.Mul(depositRate).Div(numeric.FromInt(100), 2)
		out.Lines[i].Deposit = deposited.Sub(out.Deposit).Round(2)
		out.Deposit = deposited
		fingerprint += fmt.Sprintf("%d/%d/%d/%d:%s;", units[i].UnitTypeID, units[i].RatePlanID,
			units[i].Adults, units[i].Children, line.Digest)
	}
	out.Digest = bookingDigest(fingerprint)
	return out
}

func loadBookingUnits(ctx context.Context, hold models.BookingHold) ([]models.BookingHoldUnit, error) {
	return model.Query[models.BookingHoldUnit]().WhereEq("property_id", hold.PropertyID).
		WhereEq("booking_hold_id", hold.ID).OrderBy("position").Get(ctx)
}

func bookedBasket(hold models.BookingHold, extras []models.BookingHoldUnit) []bookingBasketUnit {
	units := []bookingBasketUnit{{UnitID: hold.UnitID, BookingSelection: BookingSelection{
		UnitTypeID: hold.UnitTypeID, RatePlanID: hold.RatePlanID, Adults: hold.Adults, Children: hold.Children,
	}}}
	for _, extra := range extras {
		units = append(units, bookingBasketUnit{UnitID: extra.UnitID, BookingSelection: BookingSelection{
			UnitTypeID: extra.UnitTypeID, RatePlanID: extra.RatePlanID, Adults: extra.Adults, Children: extra.Children,
		}})
	}
	return units
}

func saveBasketAcceptance(ctx context.Context, hold *models.BookingHold, extras []models.BookingHoldUnit, quote BookingQuote, units []bookingBasketUnit) error {
	primary := quote
	if len(extras) != 0 {
		primary = quote.Lines[0]
		hold.PrimaryDeposit = &primary.Deposit
	}
	snapshot, err := json.Marshal(primary.nightPrices)
	if err != nil {
		return err
	}
	hold.UnitID, hold.AcceptedNights = units[0].UnitID, new(string(snapshot))
	for i := range extras {
		line, unit := quote.Lines[i+1], units[i+1]
		snapshot, err := json.Marshal(line.nightPrices)
		if err != nil {
			return err
		}
		extras[i].UnitID, extras[i].Deposit, extras[i].AcceptedNights = unit.UnitID, line.Deposit, new(string(snapshot))
		if err := model.Save(ctx, &extras[i]); err != nil {
			return err
		}
	}
	return model.Save(ctx, hold)
}
