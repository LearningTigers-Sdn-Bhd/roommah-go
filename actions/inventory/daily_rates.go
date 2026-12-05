package inventory

import (
	"context"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/events"
	"app/models"
)

var (
	ErrRateRangeInvalid      = errors.New("end date must be on or after start date")
	ErrRateUnitTypeNotLinked = errors.New("this rate plan does not sell the selected unit type")
	ErrRateMinExceedsMax     = errors.New("minimum stay cannot exceed maximum stay")
	ErrRateNothingToExtend   = errors.New("no saved daily rates found to extend")
)

type DailyRateEntry struct {
	Date              date.Date
	Amount            *numeric.Decimal
	OccupancyPrices   map[int]numeric.Decimal
	MinStay           *int
	MaxStay           *int
	ClosedToArrival   *bool
	ClosedToDeparture *bool
	StopSell          *bool
}

func SaveDailyRates(ctx context.Context, prop *models.Property, actor *models.User, planID, unitTypeID int64, entries []DailyRateEntry) error {
	if len(entries) == 0 {
		return nil
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		plan, err := model.Query[models.RatePlan]().WhereEq("id", planID).WhereEq("property_id", prop.ID).First(ctx)
		if err != nil {
			return err
		}
		if plan.IsArchived() {
			return ErrRatePlanArchived
		}
		linked, err := IsPlanLinkedToUnitType(ctx, plan.ID, unitTypeID)
		if err != nil {
			return err
		}
		if !linked {
			return ErrRateUnitTypeNotLinked
		}

		for _, entry := range entries {
			if err := upsertDailyRate(ctx, prop.ID, unitTypeID, plan.ID, entry); err != nil {
				return err
			}
		}

		return core.LogActivity(ctx, new(prop.ID), actor, "rates.updated", "rate_plan", plan.ID, map[string]any{
			"unit_type_id": unitTypeID, "dates": len(entries),
		})
	})
	if err != nil {
		return err
	}
	minD, maxD := entries[0].Date, entries[0].Date
	for _, e := range entries[1:] {
		if e.Date.Before(minD) {
			minD = e.Date
		}
		if e.Date.After(maxD) {
			maxD = e.Date
		}
	}
	_ = event.Dispatch(ctx, events.ChannelARIDirty{
		PropertyID: prop.ID, UnitTypeID: unitTypeID, RatePlanID: new(planID),
		Kind: models.ARIKindRestrictions, From: minD, To: maxD,
	})
	return nil
}

func ExtendDailyRates(ctx context.Context, prop *models.Property, actor *models.User, planID int64) (int, error) {
	written, err := db.TransactionValue(ctx, func(ctx context.Context) (int, error) {
		plan, err := model.Query[models.RatePlan]().WhereEq("id", planID).WhereEq("property_id", prop.ID).First(ctx)
		if err != nil {
			return 0, err
		}
		if plan.IsArchived() {
			return 0, ErrRatePlanArchived
		}

		unitTypeIDs, err := db.Select[int64](ctx, "select unit_type_id from rate_plan_unit_types where rate_plan_id = ?", plan.ID)
		if err != nil {
			return 0, err
		}

		written := 0
		for _, utID := range unitTypeIDs {
			n, err := extendUnitTypeRates(ctx, prop, plan.ID, utID)
			if err != nil {
				return 0, err
			}
			written += n
		}
		if written == 0 {
			return 0, ErrRateNothingToExtend
		}

		err = core.LogActivity(ctx, new(prop.ID), actor, "rates.extended", "rate_plan", plan.ID, map[string]any{"days_written": written})
		return written, err
	})
	if err == nil && written > 0 {
		today := core.PropertyToday(ctx, prop.ID)
		_ = event.Dispatch(ctx, events.ChannelARIDirty{
			PropertyID: prop.ID, RatePlanID: new(planID), Kind: models.ARIKindRates,
			From: today, To: today.AddDays(ChannelARIHorizonDays),
		})
	}
	return written, err
}

func extendUnitTypeRates(ctx context.Context, prop *models.Property, planID, unitTypeID int64) (int, error) {
	lastSeven, err := db.Select[models.DailyRate](ctx, `
		select * from daily_rates
		where property_id = ? and unit_type_id = ? and rate_plan_id = ? and amount is not null
		order by date desc
		limit 7
	`, prop.ID, unitTypeID, planID)
	if err != nil || len(lastSeven) == 0 {
		return 0, err
	}

	byWeekday := map[int]models.DailyRate{}
	occByRate := map[int64]map[int]numeric.Decimal{}
	for _, r := range lastSeven {
		byWeekday[int(r.Date.Weekday())] = r
		occs, err := model.Query[models.RateOccupancyPrice]().WhereEq("daily_rate_id", r.ID).Get(ctx)
		if err != nil {
			return 0, err
		}
		if len(occs) > 0 {
			m := map[int]numeric.Decimal{}
			for _, o := range occs {
				m[o.Adults] = o.Amount
			}
			occByRate[r.ID] = m
		}
	}

	start := lastSeven[0].Date.AddDays(1)
	if start.Before(prop.BusinessDate) {
		start = prop.BusinessDate
	}
	end := start.AddMonths(12)

	count := 0
	for d := start; d.Before(end); d = d.AddDays(1) {
		src, ok := byWeekday[int(d.Weekday())]
		if !ok {
			src = lastSeven[0]
		}
		// Copy amount, occupancy prices, min_stay, max_stay; never copy stop_sell/CTA/CTD.
		err := upsertDailyRate(ctx, prop.ID, unitTypeID, planID, DailyRateEntry{
			Date:            d,
			Amount:          src.Amount,
			OccupancyPrices: occByRate[src.ID],
			MinStay:         src.MinStay,
			MaxStay:         src.MaxStay,
		})
		if err != nil {
			return 0, err
		}
		count++
	}
	return count, nil
}

func upsertDailyRate(ctx context.Context, propertyID, unitTypeID, planID int64, entry DailyRateEntry) error {
	existing, err := model.Query[models.DailyRate]().
		WhereEq("unit_type_id", unitTypeID).
		WhereEq("rate_plan_id", planID).
		WhereEq("date", entry.Date).
		First(ctx)
	found := err == nil
	if err != nil && !db.IsNotFound(err) {
		return err
	}

	row := existing
	if !found {
		row = models.DailyRate{
			PropertyID: propertyID,
			UnitTypeID: unitTypeID,
			RatePlanID: planID,
			Date:       entry.Date,
		}
	}

	if entry.Amount != nil {
		rounded := entry.Amount.Round(2)
		row.Amount = &rounded
	}
	if entry.MinStay != nil {
		row.MinStay = entry.MinStay
	}
	if entry.MaxStay != nil {
		row.MaxStay = entry.MaxStay
	}
	if row.MinStay != nil && row.MaxStay != nil && *row.MinStay > *row.MaxStay {
		return ErrRateMinExceedsMax
	}
	if entry.ClosedToArrival != nil {
		row.ClosedToArrival = *entry.ClosedToArrival
	}
	if entry.ClosedToDeparture != nil {
		row.ClosedToDeparture = *entry.ClosedToDeparture
	}
	if entry.StopSell != nil {
		row.StopSell = *entry.StopSell
	}

	if found {
		_, err = db.Exec(ctx, `
			update daily_rates
			set amount = ?, min_stay = ?, max_stay = ?,
				closed_to_arrival = ?, closed_to_departure = ?, stop_sell = ?, updated_at = now()
			where id = ?
		`, row.Amount, row.MinStay, row.MaxStay, row.ClosedToArrival, row.ClosedToDeparture, row.StopSell, row.ID)
	} else {
		err = model.Create(ctx, &row)
		if err == nil && (row.ClosedToArrival || row.ClosedToDeparture || row.StopSell) {
			_, err = db.Exec(ctx, `
				update daily_rates set closed_to_arrival = ?, closed_to_departure = ?, stop_sell = ? where id = ?
			`, row.ClosedToArrival, row.ClosedToDeparture, row.StopSell, row.ID)
		}
	}
	if err != nil {
		return err
	}

	if entry.OccupancyPrices != nil {
		return replaceOccupancyPrices(ctx, row.ID, entry.OccupancyPrices)
	}

	return nil
}

func replaceOccupancyPrices(ctx context.Context, dailyRateID int64, prices map[int]numeric.Decimal) error {
	if _, err := db.Exec(ctx, "delete from rate_occupancy_prices where daily_rate_id = ?", dailyRateID); err != nil {
		return err
	}
	for adults, amt := range prices {
		occ := models.RateOccupancyPrice{DailyRateID: dailyRateID, Adults: adults, Amount: amt.Round(2)}
		if err := model.Create(ctx, &occ); err != nil {
			return err
		}
	}
	return nil
}

func IsPlanLinkedToUnitType(ctx context.Context, planID, unitTypeID int64) (bool, error) {
	return db.SelectOne[bool](ctx, `
		select exists(
			select 1 from rate_plan_unit_types where rate_plan_id = ? and unit_type_id = ?
		) or exists(
			select 1 from rate_plans where id = ? and unit_type_id = ?
		)
	`, planID, unitTypeID, planID, unitTypeID)
}
