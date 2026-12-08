package portal

import (
	"context"
	"errors"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/inventory"
	"app/actions/ledger"
	"app/models"
)

type OfferInput struct {
	Arrival   date.Date `json:"arrival_date"`
	Departure date.Date `json:"departure_date"`
	BookingLine
	Previous []BookingLine `json:"previous"`
}

type Offer struct {
	UnitTypeID int64           `json:"unit_type_id"`
	Name       string          `json:"name"`
	Total      numeric.Decimal `json:"total"`
	Available  int             `json:"available"`
	Reason     string          `json:"reason,omitempty"`
}

func Offers(ctx context.Context, prop *models.Property, company models.Company, input OfferInput) ([]Offer, error) {
	if company.Status == models.CompanySuspended {
		return nil, ErrCompanySuspended
	}
	if input.Rooms < 1 || input.Rooms > 99 || len(input.Previous) > 19 {
		return nil, ErrBookingLines
	}
	if err := inventory.ValidateOnlineStay(prop.BusinessDate, input.Arrival, input.Departure, input.Adults, len(input.ChildAges)); err != nil {
		return nil, err
	}
	rates, err := inventory.CompanyBookingRatePlans(ctx, prop.ID, &company.ID, inventory.CompanyRatePortal)
	if err != nil {
		return nil, err
	}
	if !slices.ContainsFunc(rates, func(rate inventory.CompanyRate) bool { return rate.ID == input.RatePlanID }) {
		return nil, ErrPlanUnavailable
	}
	unitTypes, err := model.Query[models.UnitType]().WhereEq("property_id", prop.ID).WhereNull("archived_at").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	offers := make([]Offer, 0, len(unitTypes))
	for _, unit := range unitTypes {
		linked, err := inventory.IsPlanLinkedToUnitType(ctx, input.RatePlanID, unit.ID)
		if err != nil {
			return nil, err
		}
		if !linked {
			continue
		}
		row, err := quoteOffer(ctx, prop, unit, input)
		if err != nil {
			return nil, err
		}
		offers = append(offers, row)
	}
	return offers, nil
}

func quoteOffer(ctx context.Context, prop *models.Property, unit models.UnitType, input OfferInput) (Offer, error) {
	row := Offer{UnitTypeID: unit.ID, Name: unit.Name}
	free, err := inventory.FreeUnits(ctx, prop.ID, unit.ID, input.Arrival, input.Departure)
	if err != nil {
		return row, err
	}
	row.Available = len(free)
	for _, previous := range input.Previous {
		if previous.UnitTypeID == unit.ID {
			row.Available -= max(0, min(99, previous.Rooms))
		}
	}
	row.Available = max(0, row.Available)
	if row.Available < input.Rooms {
		row.Reason = "There are not enough units for these dates."
		return row, nil
	}
	if input.Adults > unit.MaxAdults || len(input.ChildAges) > unit.MaxChildren {
		row.Reason = "This unit type cannot accommodate your party."
		return row, nil
	}
	stay := input.ledgerInput(input.Arrival, input.Departure)
	stay.UnitTypeID = unit.ID
	amount, err := ledger.QuotePortalUnit(ctx, prop, unit, stay)
	if errors.Is(err, inventory.ErrRestrictionBlocked) || errors.Is(err, inventory.ErrRateMissing) {
		row.Reason = "This rate is unavailable for these dates."
		return row, nil
	}
	if err != nil {
		return row, err
	}
	row.Total = amount.Mul(numeric.FromInt(int64(input.Rooms))).Round(2)
	return row, nil
}
