package reports

import (
	"context"
	"slices"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/actions/access"
	"app/actions/ledger"
	"app/models"
)

type RoomDay struct {
	DayUseSold    int             `json:"day_use_sold"`
	DayUseRevenue numeric.Decimal `json:"day_use_revenue"`
	Day           date.Date       `json:"day"`
	Basis         string          `json:"basis"`
	Available     int             `json:"available"`
	Occupied      int             `json:"occupied"`
	Complimentary int             `json:"complimentary"`
	Guests        int             `json:"guests"`
	Room          numeric.Decimal `json:"room"`
	Extras        numeric.Decimal `json:"extras"`
	Tax           numeric.Decimal `json:"tax"`
	Receipts      numeric.Decimal `json:"receipts"`
}

func (d *RoomDay) Add(o RoomDay) {
	d.DayUseSold += o.DayUseSold
	d.DayUseRevenue = d.DayUseRevenue.Add(o.DayUseRevenue)
	d.Available += o.Available
	d.Occupied += o.Occupied
	d.Complimentary += o.Complimentary
	d.Guests += o.Guests
	d.Room = d.Room.Add(o.Room)
	d.Extras = d.Extras.Add(o.Extras)
	d.Tax = d.Tax.Add(o.Tax)
	d.Receipts = d.Receipts.Add(o.Receipts)
}

func (d RoomDay) Occupancy() numeric.Decimal {
	return ratio(numeric.FromInt(int64(d.Occupied)*100), d.Available)
}

func (d RoomDay) ADR() numeric.Decimal { return ratio(d.Room, d.Occupied-d.Complimentary) }

func (d RoomDay) RevPAR() numeric.Decimal { return ratio(d.Room, d.Available-d.Complimentary) }

func ratio(amount numeric.Decimal, count int) numeric.Decimal {
	if count <= 0 {
		return numeric.FromInt(0).Round(2)
	}
	return amount.Div(numeric.FromInt(int64(count)), 2)
}

func RoomDays(ctx context.Context, p *models.Property, f Filters, forecast bool) ([]RoomDay, error) {
	if !forecast && p.BusinessDate.Before(f.To) {
		f.To = p.BusinessDate
	}
	if f.To.Before(f.From) {
		return nil, nil
	}
	rows, err := db.Select[RoomDay](ctx, roomDaysQuery, p.ID, p.BusinessDate, f.From, f.To)
	if err != nil || !forecast {
		return rows, err
	}
	return rows, addNightForecast(ctx, p, f, rows)
}

const roomDaysQuery = `
	with scope as (select ?::bigint as property_id, ?::date as today, ?::date as first, ?::date as last),
	days as (
		select (p.first + day_offsets.days_after_start)::date as day, p.*
		from scope p cross join lateral generate_series(0, p.last - p.first) day_offsets(days_after_start)
	),
	supply as (
		select d.day, count(u.id) as units from days d
		left join units u on u.property_id = d.property_id and u.archived_at is null
			and not exists (select 1 from unit_blocks b where b.unit_id = u.id and b.property_id = d.property_id
				and b.completed_at is null and d.day between b.starts_on and b.ends_on)
		where d.day >= d.today group by d.day
	),
	bookings as (
		select n.date as day, count(*) as occupied, count(*) filter(where s.free_stay_kind<>'standard') as free,
			sum(s.adults + s.children) as guests
		from scope p join stays s on s.property_id = p.property_id and not s.test_booking
		join stay_nights n on n.stay_id = s.id and n.date between p.first and p.last
		where s.status in ('checked_in','checked_out') or (s.status = 'confirmed' and n.date >= p.today)
		group by n.date
	),
    day_use as (
        select s.arrival_date as day, count(*) as sold
        from scope p join stays s on s.property_id = p.property_id and not s.test_booking
        where s.stay_type = 'day_use' and s.status in ('checked_in','checked_out')
            and s.arrival_date between p.first and p.last group by s.arrival_date
    ),
    day_use_revenue as (
        select l.posting_date as day, sum(l.amount) as revenue
        from scope p join folios f on f.property_id = p.property_id and f.status <> 'voided'
        join folio_lines l on l.folio_id = f.id and l.posting_date between p.first and p.last
        left join folio_lines parent on parent.id = l.parent_line_id
        join stays s on s.property_id = p.property_id and not s.test_booking
            and s.id = case when l.source_type = 'stay_day_use' then l.source_id
                when parent.source_type = 'stay_day_use' and l.kind = 'adjustment' then parent.source_id end
        group by l.posting_date
    ),
	revenue as (
		select l.posting_date as day,
			sum(l.amount) filter(where l.kind = 'charge' and l.source_type = 'stay_night' and s.free_stay_kind = 'standard') as room,
			sum(l.amount) filter(where l.kind = 'charge' and coalesce(l.source_type, '') not in ('stay_night', 'stay_day_use')) as extras,
			sum(l.amount) filter(where l.kind = 'tax') as tax,
			-sum(l.amount) filter(where l.kind in ('payment','refund')) as receipts
		from scope p join folios f on f.property_id = p.property_id and f.status <> 'voided'
		join stays s on s.id = f.stay_id and s.property_id = p.property_id and not s.test_booking
		join folio_lines l on l.folio_id = f.id and l.posting_date between p.first and p.last
		group by l.posting_date
	)
	select d.day, case when d.day < d.today then 'Actual' when d.day = d.today then 'Today' else 'Forecast' end as basis,
		coalesce(ds.units_available, sp.units, 0) as available, coalesce(ds.units_occupied,ds.units_sold,b.occupied,0) as occupied,
		case when ds.id is null then coalesce(b.free,0) else coalesce(ds.units_blocked_free,0) end as complimentary, coalesce(ds.in_house_guests, b.guests, 0) as guests,
		coalesce(ds.room_revenue, r.room, 0) as room,
        coalesce(ds.day_use_sold, du.sold, 0) as day_use_sold,
        coalesce(ds.day_use_revenue, dr.revenue, 0) as day_use_revenue, coalesce(r.extras, 0) as extras,
		coalesce(r.tax, 0) as tax, coalesce(r.receipts, 0) as receipts
	from days d left join supply sp on sp.day = d.day left join bookings b on b.day = d.day
	left join revenue r on r.day = d.day
    left join day_use du on du.day = d.day left join day_use_revenue dr on dr.day = d.day
	left join daily_statistics ds on ds.property_id = d.property_id and ds.business_date = d.day and d.day < d.today
	where d.day >= d.today or ds.id is not null order by d.day
`

func addNightForecast(ctx context.Context, p *models.Property, f Filters, days []RoomDay) error {
	if f.To.Before(p.BusinessDate) {
		return nil
	}
	taxes, err := ledger.UnitRevenueTaxes(ctx, p.ID)
	if err != nil {
		return err
	}
	domesticTaxes := slices.DeleteFunc(slices.Clone(taxes), func(t models.Tax) bool { return t.ForeignGuestsOnly })
	nights, err := db.Select[struct {
		Day      date.Date
		Amount   numeric.Decimal
		Domestic bool
	}](ctx, unpostedNightsQuery, p.ID, f.From, f.To, p.BusinessDate)
	if err != nil {
		return err
	}
	byDate := make(map[date.Date]*RoomDay, len(days))
	for i := range days {
		byDate[days[i].Day] = &days[i]
	}
	for _, n := range nights {
		applicable := taxes
		if n.Domestic {
			applicable = domesticTaxes
		}
		amounts, err := access.CalculateTaxes(n.Amount, 1, applicable)
		if err != nil {
			return err
		}
		if day := byDate[n.Day]; day != nil {
			day.Room = day.Room.Add(amounts.Net)
			for _, line := range amounts.Taxes {
				day.Tax = day.Tax.Add(line.Amount)
			}
		}
	}
	return nil
}

const unpostedNightsQuery = `
	select n.date as day, n.amount, exists(
		select 1 from booking_holds h where h.property_id = s.property_id and not h.foreign_guest and
		(h.stay_id = s.id or exists(select 1 from booking_hold_units bu
			where bu.booking_hold_id = h.id and bu.property_id = s.property_id and bu.stay_id = s.id))
	) as domestic
	from stays s join stay_nights n on n.stay_id = s.id
	where s.property_id = ? and n.date between ? and ? and n.date >= ? and not s.test_booking and s.free_stay_kind = 'standard'
		and s.status in ('confirmed','checked_in','checked_out')
		and not exists(select 1 from folio_lines l join folios f on f.id = l.folio_id
			where f.stay_id = s.id and f.property_id = s.property_id and l.idempotency_key = 'night:' || n.id)
`

func roomStatistics(forecast bool) func(context.Context, *models.Property, Filters) ([]Section, error) {
	return func(ctx context.Context, p *models.Property, f Filters) ([]Section, error) {
		rows, err := RoomDays(ctx, p, f, forecast)
		if err != nil {
			return nil, err
		}
		var total RoomDay
		section := Section{Columns: labels("Date|Basis|#Available|#Occupied|#Complimentary|%Occupancy|=ADR|=RevPAR|$Room revenue|#Day use sold|$Day use revenue|#Guests"), Rows: make([][]string, 0, len(rows))}
		if forecast {
			section.Columns = append(section.Columns, labels("$Extra charges|$Tax|$Receipts")...)
		}
		for _, day := range rows {
			section.Rows = append(section.Rows, roomDayCells(day, forecast))
			total.Add(day)
		}
		section.Totals = roomDayCells(total, forecast)
		section.Totals[0] = "Total"
		return []Section{section}, nil
	}
}

func roomDayCells(d RoomDay, forecast bool) []string {
	cells := []string{d.Day.String(), d.Basis, strconv.Itoa(d.Available), strconv.Itoa(d.Occupied), strconv.Itoa(d.Complimentary),
		d.Occupancy().Round(2).String(), d.ADR().Round(2).String(), d.RevPAR().Round(2).String(), d.Room.Round(2).String(), strconv.Itoa(d.DayUseSold), d.DayUseRevenue.Round(2).String(), strconv.Itoa(d.Guests)}
	if forecast {
		receipts := d.Receipts.Round(2).String()
		if d.Basis == "Forecast" {
			receipts = ""
		}
		cells = append(cells, d.Extras.Round(2).String(), d.Tax.Round(2).String(), receipts)
	}
	return cells
}
