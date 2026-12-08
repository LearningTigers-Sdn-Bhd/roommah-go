package ledger

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/models"
)

// SnapshotDailyStatistics calculates and upserts daily_statistics and daily_revenue for a business date.
// Safe to run multiple times for the same (property_id, business_date).
func SnapshotDailyStatistics(ctx context.Context, propertyID int64, bizDate date.Date) (models.DailyStatistic, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.DailyStatistic, error) {
		stat, err := computeDailyStatisticsTx(ctx, propertyID, bizDate)
		if err != nil {
			return models.DailyStatistic{}, err
		}
		if err := upsertDailyStatisticTx(ctx, &stat); err != nil {
			return models.DailyStatistic{}, err
		}
		if err := snapshotDailyRevenueTx(ctx, propertyID, bizDate); err != nil {
			return models.DailyStatistic{}, err
		}
		return stat, nil
	})
}

func computeDailyStatisticsTx(ctx context.Context, propertyID int64, d date.Date) (models.DailyStatistic, error) {
	unitsAvail, err := db.SelectOne[int](ctx, `
		select count(*) from units u
		where u.property_id = ? and u.archived_at is null
		  and not exists (
			select 1 from unit_blocks ub
			where ub.unit_id = u.id and ub.completed_at is null
			  and ub.starts_on <= ? and ub.ends_on >= ?
		  )
	`, propertyID, d, d)
	if err != nil {
		return models.DailyStatistic{}, err
	}

	nights, err := countSnapshotNights(ctx, propertyID, d)
	if err != nil {
		return models.DailyStatistic{}, err
	}
	unitsSold := nights.Occupied - nights.Free

	roomRev, err := db.SelectOne[numeric.Decimal](ctx, `
		select coalesce(sum(fl.amount), 0)
		from folio_lines fl
		join folios f on f.id = fl.folio_id
		join stays st on st.id=f.stay_id and st.property_id=f.property_id and st.free_stay_kind='standard'
		where f.property_id = ? and fl.posting_date = ?
		  and fl.kind = 'charge' and fl.source_type = 'stay_night'
	`, propertyID, d)
	if err != nil {
		return models.DailyStatistic{}, err
	}
	roomRev = roomRev.Round(2)

	arrivals, departures, noShows, inHouseGuests, err := countDailyMovementsTx(ctx, propertyID, d)
	if err != nil {
		return models.DailyStatistic{}, err
	}

	occ := numeric.MustParse("0.0000")
	revpar := numeric.MustParse("0.00")
	adr := numeric.MustParse("0.00")
	if unitsAvail > 0 {
		occ = numeric.FromInt(int64(nights.Occupied)).Mul(numeric.FromInt(100)).Div(numeric.FromInt(int64(unitsAvail)), 4).Round(4)
	}
	if sellable := unitsAvail - nights.Free; sellable > 0 {
		revpar = roomRev.Div(numeric.FromInt(int64(sellable)), 2).Round(2)
	}
	if unitsSold > 0 {
		adr = roomRev.Div(numeric.FromInt(int64(unitsSold)), 2).Round(2)
	}

	dayUse, err := dayUseStatistics(ctx, propertyID, d)
	if err != nil {
		return models.DailyStatistic{}, err
	}
	return models.DailyStatistic{
		DayUseSold: dayUse.Sold, DayUseRevenue: dayUse.Revenue,
		PropertyID: propertyID, BusinessDate: d,
		UnitsAvailable: unitsAvail, UnitsSold: unitsSold, UnitsOccupied: new(nights.Occupied), UnitsBlockedFree: new(nights.Free),
		Occupancy: occ, ADR: adr, RevPAR: revpar, RoomRevenue: roomRev,
		Arrivals: arrivals, Departures: departures, NoShows: noShows, InHouseGuests: inHouseGuests,
	}, nil
}

func countDailyMovementsTx(ctx context.Context, propertyID int64, d date.Date) (int, int, int, int, error) {
	arrivals, err := db.SelectOne[int](ctx, `
		select count(*) from stays
		where property_id = ? and arrival_date = ? and status in ('checked_in', 'checked_out')
	`, propertyID, d)
	if err != nil {
		return 0, 0, 0, 0, err
	}
	departures, err := db.SelectOne[int](ctx, `
		select count(*) from stays
		where property_id = ? and departure_date = ? and status = 'checked_out'
	`, propertyID, d)
	if err != nil {
		return 0, 0, 0, 0, err
	}
	noShows, err := db.SelectOne[int](ctx, `
		select count(*) from activity_logs
		where property_id = ? and event = 'reservation.no_show'
		  and properties->>'business_date' = ?
	`, propertyID, d.String())
	if err != nil {
		return 0, 0, 0, 0, err
	}
	inHouseGuests, err := db.SelectOne[int](ctx, `
		select coalesce(sum(adults + children), 0) from stays
		where property_id = ? and status = 'checked_in'
	`, propertyID)
	return arrivals, departures, noShows, inHouseGuests, err
}

func upsertDailyStatisticTx(ctx context.Context, s *models.DailyStatistic) error {
	_, err := db.Exec(ctx, `
		insert into daily_statistics (
			property_id, business_date, units_available, units_sold, units_occupied, units_blocked_free,
			occupancy, adr, revpar, room_revenue,
			arrivals, departures, no_shows, in_house_guests, day_use_sold, day_use_revenue,
			created_at, updated_at
		) values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, now(), now())
		on conflict (property_id, business_date) do update set
			units_available = excluded.units_available,
			units_sold = excluded.units_sold,
			units_occupied=excluded.units_occupied,
			units_blocked_free=excluded.units_blocked_free,
			occupancy = excluded.occupancy,
			adr = excluded.adr,
			revpar = excluded.revpar,
			room_revenue = excluded.room_revenue,
			arrivals = excluded.arrivals,
			departures = excluded.departures,
			no_shows = excluded.no_shows,
			in_house_guests = excluded.in_house_guests,
 day_use_sold = excluded.day_use_sold, day_use_revenue = excluded.day_use_revenue,
			updated_at = now()
	`, s.PropertyID, s.BusinessDate, s.UnitsAvailable, s.UnitsSold, s.UnitsOccupied, s.UnitsBlockedFree,
		s.Occupancy, s.ADR, s.RevPAR, s.RoomRevenue,
		s.Arrivals, s.Departures, s.NoShows, s.InHouseGuests, s.DayUseSold, s.DayUseRevenue)
	return err
}

func snapshotDailyRevenueTx(ctx context.Context, propertyID int64, d date.Date) error {
	type revRow struct {
		CodeKey           string          `db:"code_key"`
		TransactionCodeID *int64          `db:"transaction_code_id"`
		Amount            numeric.Decimal `db:"amount"`
		LineCount         int             `db:"line_count"`
	}
	rows, err := db.Select[revRow](ctx, `
		select
			case
				when fl.kind = 'tax' then 'TAX'
				when fl.kind = 'adjustment' then 'DISCOUNT'
				when fl.source_type = 'stay_day_use' then du.code
                when tc.code is not null then tc.code
				when fl.source_type = 'stay_night' then 'ROOM'
				else 'MANUAL'
			end as code_key,
			min(coalesce(ci.transaction_code_id, du.id)) as transaction_code_id,
			coalesce(sum(fl.amount), 0) as amount,
			count(*)::int as line_count
		from folio_lines fl
		join folios f on f.id = fl.folio_id
		left join charge_items ci on ci.id = fl.charge_item_id
		left join transaction_codes tc on tc.id = ci.transaction_code_id
        left join transaction_codes du on du.property_id = f.property_id and du.system_key = 'day_use_revenue' and fl.source_type = 'stay_day_use'
		where f.property_id = ? and fl.posting_date = ?
		  and fl.kind in ('charge', 'tax', 'adjustment')
		group by 1
		order by 1
	`, propertyID, d)
	if err != nil {
		return err
	}

	if _, err := db.Exec(ctx, "delete from daily_revenue where property_id = ? and business_date = ?", propertyID, d); err != nil {
		return err
	}
	for _, r := range rows {
		if _, err := db.Exec(ctx, `
			insert into daily_revenue (property_id, business_date, code_key, transaction_code_id, amount, line_count, created_at, updated_at)
			values (?, ?, ?, ?, ?, ?, now(), now())
		`, propertyID, d, r.CodeKey, r.TransactionCodeID, r.Amount.Round(2), r.LineCount); err != nil {
			return err
		}
	}
	return nil
}

type occupiedNights struct {
	Occupied int
	Free     int
}

func countSnapshotNights(ctx context.Context, propertyID int64, businessDate date.Date) (occupiedNights, error) {
	return db.SelectOne[occupiedNights](ctx, `
		select count(*) as occupied,count(*) filter(where s.free_stay_kind<>'standard') as free
		from stays s join stay_nights sn on sn.stay_id=s.id and sn.date=?
		where s.property_id=? and s.status in ('checked_in','checked_out') and not s.test_booking
	`, businessDate, propertyID)
}
