package ledger

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/actions/inventory"
	"app/models"
)

func importArrivalStay(ctx context.Context, prop *models.Property, actor *models.User, group models.StayGroup, row ArrivalImportRow, reason string, override bool) error {
	input := CreateStayInput{
		StayGroupID: &group.ID, UnitTypeID: row.unitTypeID, UnitID: row.unitID,
		ArrivalDate: row.Arrival, DepartureDate: row.Departure,
		Adults: row.Adults, Children: row.Children, Notes: core.TrimOptional(&row.Notes),
		OverrideTotal: &row.Total, OverrideReason: new("Old system price (" + row.Reference + ")"),
		AllowRestrictionOverride: override, RestrictionOverrideReason: &reason,
	}
	for range row.Children {
		input.ChildAges = append(input.ChildAges, 6)
	}
	unitType, plan, quote, err := quoteImportedArrival(ctx, prop, row, input)
	if err != nil {
		return err
	}
	guest, err := importArrivalGuest(ctx, prop.ID, row.Guest)
	if err != nil {
		return err
	}
	stay, err := InsertStayAndNights(ctx, prop, actor, unitType, row.unitID, plan, guest, quote, input)
	if err != nil {
		return err
	}
	if row.Outcome.IsPast() || row.unitID == nil {
		if err := applyImportedStayStatus(ctx, prop, actor, &stay, row); err != nil {
			return err
		}
	}
	if err := recordOldSystemDepositTx(ctx, prop, actor, stay, row.Reference, row.Deposit); err != nil {
		return err
	}
	if row.Outcome.IsPast() {
		return nil
	}
	return RecordBookingWebhook(ctx, prop, stay, models.WebhookBookingCreated)
}

func quoteImportedArrival(ctx context.Context, prop *models.Property, row ArrivalImportRow, input CreateStayInput) (models.UnitType, models.RatePlan, inventory.StayQuote, error) {
	unitType, err := LockUnitType(ctx, prop.ID, row.unitTypeID)
	if err != nil {
		return unitType, models.RatePlan{}, inventory.StayQuote{}, err
	}
	plan, err := db.SelectOne[models.RatePlan](ctx, `
		select p.* from rate_plans p
		where p.property_id = ? and (p.unit_type_id = ? or exists (
			select 1 from rate_plan_unit_types u where u.rate_plan_id = p.id and u.unit_type_id = ?
		)) and p.active and p.archived_at is null and not p.is_complimentary
		order by p.id limit 1
	`, prop.ID, unitType.ID, unitType.ID)
	if db.IsNotFound(err) {
		return unitType, plan, inventory.StayQuote{}, &ArrivalImportError{Row: row.Number, Problem: "No suitable rate plan for this unit type."}
	}
	if err != nil {
		return unitType, plan, inventory.StayQuote{}, err
	}
	if err := validateImportedAvailability(ctx, prop, row, plan.ID, input); err != nil {
		return unitType, plan, inventory.StayQuote{}, err
	}
	quote, err := inventory.QuoteStay(ctx, plan, unitType, row.Arrival, row.Departure, row.Adults, row.Children, input.ChildAges...)
	if errors.Is(err, inventory.ErrRateMissing) {
		for day := row.Arrival; day.Before(row.Departure); day = day.AddDays(1) {
			quote.Nights = append(quote.Nights, inventory.QuotedNight{Date: day})
		}
		err = nil
	}
	if err != nil {
		return unitType, plan, quote, &ArrivalImportError{Row: row.Number, Problem: err.Error()}
	}
	return unitType, plan, quote, nil
}

func validateImportedAvailability(ctx context.Context, prop *models.Property, row ArrivalImportRow, planID int64, input CreateStayInput) error {
	if !row.Outcome.IsPast() {
		if err := CheckStayRestrictions(ctx, planID, row.unitTypeID, input); err != nil {
			return &ArrivalImportError{Row: row.Number, Problem: err.Error()}
		}
	}
	available, err := inventory.UnitTypeAvailability(ctx, prop.ID, []int64{row.unitTypeID}, row.Arrival, row.Departure)
	if err != nil {
		return err
	}
	if inventory.AvailableForStay(available[row.unitTypeID]) < 1 {
		return &ArrivalImportError{Row: row.Number, Problem: "No unit of this type is free for these dates."}
	}
	if row.unitID != nil {
		if _, err := pickUnitForStay(ctx, prop.ID, row.unitTypeID, row.unitID, row.Arrival, row.Departure); err != nil {
			return &ArrivalImportError{Row: row.Number, Problem: err.Error()}
		}
	}
	return nil
}

func applyImportedStayStatus(ctx context.Context, prop *models.Property, actor *models.User, stay *models.Stay, row ArrivalImportRow) error {
	if row.unitID == nil {
		stay.Overbooked = false
	}
	if row.Outcome.IsPast() {
		zone := core.PropertyLocation(ctx, prop.ID)
		stay.CheckedInAt = historicalArrivalTime(row.Arrival, row.ArrivalTime, "15:00", zone)
		stay.Status = models.StayCheckedIn
		if row.Outcome == models.ArrivalImportPastCompleted {
			stay.Status = models.StayCheckedOut
			stay.CheckedOutAt = historicalArrivalTime(row.Departure, row.DepartureTime, "12:00", zone)
		}
	}
	if err := model.Save(ctx, stay); err != nil {
		return err
	}
	if row.Outcome.IsPast() {
		for day := row.Arrival; day.Before(row.Departure) && day.Before(prop.BusinessDate); day = day.AddDays(1) {
			if _, err := PostNightCharge(ctx, prop, actor, stay.ID, &day); err != nil {
				return err
			}
		}
	}
	return nil
}

func historicalArrivalTime(day date.Date, clock, fallback string, zone *time.Location) *time.Time {
	if clock == "" {
		clock = fallback
	}
	ts, err := time.ParseInLocation("2006-01-02 15:04", day.String()+" "+clock, zone)
	if err != nil {
		ts = day.In(zone)
	}
	return &ts
}
