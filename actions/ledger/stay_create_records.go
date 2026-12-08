package ledger

import (
	"context"
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/actions/inventory"
	"app/models"
)

func InsertStayAndNights(
	ctx context.Context,
	prop *models.Property,
	actor *models.User,
	unitType models.UnitType,
	unitID *int64,
	plan models.RatePlan,
	guest models.Guest,
	quote inventory.StayQuote,
	input CreateStayInput,
) (models.Stay, error) {
	if err := validateFreeStay(ctx, prop.ID, unitID, input); err != nil {
		return models.Stay{}, err
	}
	if err := validateMarketSegment(ctx, prop.ID, input.MarketSegmentID); err != nil {
		return models.Stay{}, err
	}
	if err := validateSalesPerson(ctx, prop.ID, input.SalesPersonID); err != nil {
		return models.Stay{}, err
	}
	ref, err := NextStayReference(ctx, prop.ID, prop.Code)
	if err != nil {
		return models.Stay{}, err
	}
	shortCode, err := GenerateShortCode(ctx, prop.ID)
	if err != nil {
		return models.Stay{}, err
	}

	var createdBy *int64
	if actor != nil {
		createdBy = new(actor.ID)
	}

	stay := models.Stay{
		PropertyID: prop.ID, Reference: ref, ShortCode: &shortCode, FreeStayKind: freeStayKind(input, plan), OwnerUseOwnerID: input.OwnerUseOwnerID,
		GuestID: guest.ID, UnitTypeID: unitType.ID, UnitID: unitID, BedID: input.BedID, WholeUnitID: input.WholeUnitID,
		RatePlanID: plan.ID, Overbooked: unitID == nil && input.BedID == nil, TestBooking: input.TestBooking,
		BookingSourceID: input.BookingSourceID, ExternalReference: core.TrimOptional(input.ExternalReference),
		MarketSegmentID: input.MarketSegmentID, SalesPersonID: input.SalesPersonID, StayGroupID: input.StayGroupID, DiscountID: input.DiscountID,
		LateArrivalExpected: input.LateArrivalExpected,
		ArrivalDate:         input.ArrivalDate, DepartureDate: input.DepartureDate,
		Adults: input.Adults, Children: max(0, input.Children),
		Status: models.StayConfirmed, Notes: core.TrimOptional(input.Notes),
		RestrictionOverrideReason: core.TrimOptional(input.RestrictionOverrideReason), CreatedBy: createdBy,
	}
	applyDayUseBlock(&stay, input.dayUse, input.OverrideTotal != nil)
	if err := model.Create(ctx, &stay); err != nil {
		return models.Stay{}, err
	}
	if err := writeStayChildAges(ctx, stay.ID, input.ChildAges); err != nil {
		return models.Stay{}, err
	}

	if err := writeStayChildren(ctx, prop, stay, unitID, plan, guest.ID, quote, input); err != nil {
		return models.Stay{}, err
	}
	total := quote.Total
	if input.OverrideTotal != nil {
		total = *input.OverrideTotal
	}
	err = core.LogActivity(ctx, new(prop.ID), actor, "reservation.created", "stay", stay.ID, map[string]any{
		"reference": stay.Reference, "free_stay_kind": stay.FreeStayKind, "owner_use_owner_id": stay.OwnerUseOwnerID,
		"market_segment_id": stay.MarketSegmentID, "sales_person_id": stay.SalesPersonID,
		"override_total": input.OverrideTotal, "override_reason": core.TrimOptional(input.OverrideReason),
		"arrival": stay.ArrivalDate.String(), "departure": stay.DepartureDate.String(), "booked_total": total.String()})
	return stay, err
}

func writeStayChildren(
	ctx context.Context,
	prop *models.Property,
	stay models.Stay,
	unitID *int64,
	plan models.RatePlan,
	guestID int64,
	quote inventory.StayQuote,
	input CreateStayInput,
) error {
	sg := models.StayGuest{StayID: stay.ID, GuestID: guestID, IsPrimary: true}
	if err := model.Create(ctx, &sg); err != nil {
		return err
	}
	for i, qn := range quote.Nights {
		if stay.IsFree() {
			qn = inventory.QuotedNight{Date: qn.Date, Amount: numeric.FromInt(0).Round(2)}
		}
		night := models.StayNight{
			StayID: stay.ID, Date: qn.Date, UnitID: unitID, BedID: stay.BedID, RatePlanID: plan.ID,
			BaseAmount: qn.BaseAmount, ExtraAmount: qn.ExtraAmount,
			SupplementAmount: qn.SupplementAmount, DiscountAmount: qn.DiscountAmount, Amount: qn.Amount,
		}
		if input.OverrideTotal != nil && (input.packageLeg || plan.IsPackage()) {
			amt := night.Amount.Round(2)
			night.OverrideAmount = &amt
			night.OverrideReason = core.TrimOptional(input.OverrideReason)
		} else {
			applyGroupNightOverride(&night, input, i, len(quote.Nights))
		}
		if err := model.Create(ctx, &night); err != nil {
			return err
		}
	}
	for kind, body := range input.Remarks {
		clean := strings.TrimSpace(body)
		if !models.IsValidRemarkKind(kind) || clean == "" {
			continue
		}
		rem := models.StayRemark{PropertyID: prop.ID, StayID: stay.ID, Kind: kind, Body: clean}
		if err := model.Create(ctx, &rem); err != nil {
			return err
		}
	}
	return nil
}
