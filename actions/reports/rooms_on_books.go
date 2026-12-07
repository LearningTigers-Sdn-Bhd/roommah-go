package reports

import (
	"context"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/models"
)

type RoomBooksTab string

const (
	RoomBooksOverview RoomBooksTab = "overview"
	RoomBooksGrid     RoomBooksTab = "on-the-books"
	RoomBooksChanges  RoomBooksTab = "changes"
)

func ParseRoomBooksTab(raw string) RoomBooksTab {
	tab := RoomBooksTab(raw)
	if tab == RoomBooksGrid || tab == RoomBooksChanges {
		return tab
	}
	return RoomBooksOverview
}

type bookedRoomDay struct {
	Day           date.Date
	Morning       int
	Arrivals      int
	Departures    int
	GroupArrivals int
	Occupied      int
	Complimentary int
	Available     int
	Revenue       numeric.Decimal
}

func roomsOnBooks(ctx context.Context, prop *models.Property, f Filters) ([]Section, error) {
	switch f.Tab {
	case RoomBooksGrid:
		days, err := bookedRoomDays(ctx, prop.ID, f.From, f.To)
		if err != nil {
			return nil, err
		}
		return []Section{roomBooksGrid(days)}, nil
	case RoomBooksChanges:
		changes, err := roomBooksChangeRows(ctx, prop, f)
		if err != nil {
			return nil, err
		}
		return roomBooksChanges(changes), nil
	default:
		return roomBooksOverview(ctx, prop, f)
	}
}

func bookedRoomDays(ctx context.Context, propertyID int64, from, to date.Date) ([]bookedRoomDay, error) {
	return db.Select[bookedRoomDay](ctx, `
		with scope as (select ?::bigint as property_id, ?::date as first_day, ?::date as last_day),
		days as (select (s.first_day + n)::date as day, s.property_id from scope s cross join lateral generate_series(0, s.last_day - s.first_day) n),
		booked as (
			select s.id, s.arrival_date, s.departure_date, s.free_stay_kind, coalesce(btrim(g.name) <> '', false) as named_group
			from scope p join stays s on s.property_id = p.property_id
			left join stay_groups g on g.property_id = s.property_id and g.id = s.stay_group_id
			where s.status in ('confirmed', 'checked_in', 'checked_out') and not s.test_booking
				and s.arrival_date <= p.last_day and s.departure_date >= p.first_day
		), nights as (
			select n.date as day, count(*) as occupied, count(*) filter(where b.free_stay_kind <> 'standard') as complimentary,
				sum(n.amount) filter(where b.free_stay_kind = 'standard') as revenue
			from scope p join booked b on true
			join stay_nights n on n.stay_id = b.id and n.date between p.first_day - 1 and p.last_day
			group by n.date
		), movements as (
			select d.day, count(*) filter(where b.arrival_date = d.day) as arrivals,
				count(*) filter(where b.departure_date = d.day) as departures,
				count(*) filter(where b.named_group and b.arrival_date = d.day) as group_arrivals
			from days d left join booked b on d.day in (b.arrival_date, b.departure_date) group by d.day
		), supply as (
			select d.day, count(u.id) as available
			from days d left join units u on u.property_id = d.property_id and u.archived_at is null and u.status = 'available'
				and not exists(select 1 from unit_blocks b where b.property_id = d.property_id and b.unit_id = u.id
					and d.day between b.starts_on and b.ends_on and b.completed_at is null)
			group by d.day
		)
		select d.day, coalesce(prev.occupied,0) as morning, m.arrivals, m.departures, m.group_arrivals,
			coalesce(n.occupied,0) as occupied, coalesce(n.complimentary,0) as complimentary,
			coalesce(ds.units_available, sp.available, 0) as available, coalesce(n.revenue,0) as revenue
		from days d join movements m on m.day = d.day left join nights n on n.day = d.day
		left join nights prev on prev.day = d.day - 1 left join supply sp on sp.day = d.day
		left join daily_statistics ds on ds.property_id = d.property_id and ds.business_date = d.day
		order by d.day
	`, propertyID, from, to)
}

func roomBooksGrid(days []bookedRoomDay) Section {
	section := Section{Title: "On the books", Columns: labels("Date|#In-house|#Arrivals|#Departures|#Group arrivals|#Rooms on books|#Complimentary|#Available rooms|%Occupancy %|=ARR|$Room revenue"), Rows: [][]string{}}
	var total bookedRoomDay
	for _, day := range days {
		section.Rows = append(section.Rows, roomBooksDayCells(day.Day.String(), strconv.Itoa(day.Morning), day))
		total.Arrivals += day.Arrivals
		total.Departures += day.Departures
		total.GroupArrivals += day.GroupArrivals
		total.Occupied += day.Occupied
		total.Complimentary += day.Complimentary
		total.Available += day.Available
		total.Revenue = total.Revenue.Add(day.Revenue)
	}
	section.Totals = roomBooksDayCells("Total", "", total)
	return section
}

func roomBooksDayCells(day, morning string, row bookedRoomDay) []string {
	return []string{day, morning, strconv.Itoa(row.Arrivals), strconv.Itoa(row.Departures), strconv.Itoa(row.GroupArrivals),
		strconv.Itoa(row.Occupied), strconv.Itoa(row.Complimentary), strconv.Itoa(row.Available),
		ratio(numeric.FromInt(int64(row.Occupied)*100), row.Available).String(), ratio(row.Revenue, row.Occupied-row.Complimentary).String(), row.Revenue.Round(2).String()}
}
