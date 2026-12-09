package operations

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/inventory"
	"app/models"
)

type CalendarUnit struct {
	ID                 int64  `json:"id"`
	Name               string `json:"name"`
	UnitTypeID         int64  `json:"unitTypeId"`
	UnitTypeName       string `json:"unitTypeName"`
	UnitGroupID        *int64 `json:"unitGroupId"`
	UnitGroupName      string `json:"unitGroupName"`
	HousekeepingStatus string `json:"housekeepingStatus"`
	HousekeepingLabel  string `json:"housekeepingLabel"`
	Status             string `json:"status"`
}

type CalendarOption struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type CalendarStay struct {
	DayUseLabel   string       `json:"dayUseLabel,omitempty"`
	DayUseStart   *int         `json:"dayUseStart,omitempty"`
	DayUseEnd     *int         `json:"dayUseEnd,omitempty"`
	ID            int64        `json:"id"`
	Reference     string       `json:"reference"`
	ShortCode     *string      `json:"shortCode"`
	GuestName     string       `json:"guestName"`
	UnitID        int64        `json:"unitId"`
	UnitTypeID    int64        `json:"unitTypeId"`
	RatePlanID    int64        `json:"ratePlanId"`
	ArrivalDate   string       `json:"arrivalDate"`
	DepartureDate string       `json:"departureDate"`
	Nights        int          `json:"nights"`
	Adults        int          `json:"adults"`
	Children      int          `json:"children"`
	Status        models.Badge `json:"status"`
	TotalAmount   string       `json:"totalAmount"`
	FolioBalance  string       `json:"folioBalance"`
	BalanceDue    bool         `json:"balanceDue"`
	CanEdit       bool         `json:"canEdit"`
	CanDragStart  bool         `json:"canDragStart"`
	StayURL       string       `json:"stayUrl"`
	FolioURL      string       `json:"folioUrl"`
}

type CalendarBlock struct {
	ID       int64  `json:"id"`
	UnitID   int64  `json:"unitId"`
	Reason   string `json:"reason"`
	Label    string `json:"label"`
	Notes    string `json:"notes"`
	StartsOn string `json:"startsOn"`
	EndsOn   string `json:"endsOn"`
}

type CalendarDayOccupancy struct {
	Date         string `json:"date"`
	Occupied     int    `json:"occupied"`
	Blocked      int    `json:"blocked"`
	Total        int    `json:"total"`
	Available    int    `json:"available"`
	OccupancyPct int    `json:"occupancyPct"`
}

type CalendarRateMap struct {
	PlanID   int64                        `json:"planId"`
	PlanName string                       `json:"planName"`
	Rates    map[int64]map[string]*string `json:"rates"`
}

type StayCalendarData struct {
	Start         string                 `json:"start"`
	End           string                 `json:"end"`
	Days          int                    `json:"days"`
	BusinessDate  string                 `json:"businessDate"`
	Currency      string                 `json:"currency"`
	Dates         []string               `json:"dates"`
	Units         []CalendarUnit         `json:"units"`
	UnitTypes     []CalendarOption       `json:"unitTypes"`
	UnitGroups    []CalendarOption       `json:"unitGroups"`
	Stays         []CalendarStay         `json:"stays"`
	Blocks        []CalendarBlock        `json:"blocks"`
	RatePlans     []CalendarRateMap      `json:"ratePlans"`
	Occupancy     []CalendarDayOccupancy `json:"occupancy"`
	Facilities    []CalendarFacilityRow  `json:"facilities"`
	FacilityCells []CalendarFacilityCell `json:"facilityCells"`
}

func BuildStayCalendar(ctx context.Context, prop *models.Property, start date.Date, days int) (StayCalendarData, error) {
	if days < 7 {
		days = 7
	}
	if days > 31 {
		days = 31
	}
	end := start.AddDays(days)
	dates := make([]string, days)
	for i := range days {
		dates[i] = start.AddDays(i).String()
	}

	units, unitTypes, unitGroups, err := loadCalendarUnits(ctx, prop.ID)
	if err != nil {
		return StayCalendarData{}, err
	}
	stays, err := loadCalendarStays(ctx, prop, start, end)
	if err != nil {
		return StayCalendarData{}, err
	}
	blocks, err := loadCalendarBlocks(ctx, prop.ID, start, end.AddDays(-1))
	if err != nil {
		return StayCalendarData{}, err
	}
	ratePlans, err := loadCalendarRates(ctx, prop.ID, start, end)
	if err != nil {
		return StayCalendarData{}, err
	}
	occ, err := buildCalendarOccupancy(ctx, prop.ID, unitTypes, start, end)
	if err != nil {
		return StayCalendarData{}, err
	}
	facilities, facilityCells, err := BuildFacilityTimeline(ctx, prop, start, end)
	if err != nil {
		return StayCalendarData{}, err
	}

	return StayCalendarData{
		Start: start.String(), End: end.AddDays(-1).String(), Days: days,
		BusinessDate: prop.BusinessDate.String(), Currency: prop.Currency,
		Dates: dates, Units: units, UnitTypes: unitTypes, UnitGroups: unitGroups,
		Stays: stays, Blocks: blocks, RatePlans: ratePlans, Occupancy: occ,
		Facilities: facilities, FacilityCells: facilityCells,
	}, nil
}

func loadCalendarUnits(ctx context.Context, propertyID int64) ([]CalendarUnit, []CalendarOption, []CalendarOption, error) {
	types, err := model.Query[models.UnitType]().WhereEq("property_id", propertyID).WhereNull("archived_at").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, nil, nil, err
	}
	groups, err := model.Query[models.UnitGroup]().WhereEq("property_id", propertyID).OrderBy("position").OrderBy("name").Get(ctx)
	if err != nil {
		return nil, nil, nil, err
	}
	units, err := model.Query[models.Unit]().WhereEq("property_id", propertyID).WhereNull("archived_at").OrderBy("position").OrderBy("name").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, nil, nil, err
	}

	typeNames := make(map[int64]string, len(types))
	typeOpts := make([]CalendarOption, len(types))
	for i, ut := range types {
		typeNames[ut.ID] = ut.Name
		typeOpts[i] = CalendarOption{ID: ut.ID, Name: ut.Name}
	}
	groupNames := make(map[int64]string, len(groups))
	groupOpts := make([]CalendarOption, len(groups))
	for i, g := range groups {
		groupNames[g.ID] = g.Name
		groupOpts[i] = CalendarOption{ID: g.ID, Name: g.Name}
	}

	out := make([]CalendarUnit, len(units))
	for i, u := range units {
		gName := ""
		if u.UnitGroupID != nil {
			gName = groupNames[*u.UnitGroupID]
		}
		out[i] = CalendarUnit{
			ID: u.ID, Name: u.Name, UnitTypeID: u.UnitTypeID, UnitTypeName: typeNames[u.UnitTypeID],
			UnitGroupID: u.UnitGroupID, UnitGroupName: gName,
			HousekeepingStatus: string(u.HousekeepingStatus), HousekeepingLabel: u.HousekeepingStatus.Label(),
			Status: string(u.Status),
		}
	}
	return out, typeOpts, groupOpts, nil
}

func loadCalendarStays(ctx context.Context, prop *models.Property, start, end date.Date) ([]CalendarStay, error) {
	type stayRow struct {
		DayUseStart   *int              `db:"day_use_start"`
		DayUseEnd     *int              `db:"day_use_end"`
		ID            int64             `db:"id"`
		Reference     string            `db:"reference"`
		ShortCode     *string           `db:"short_code"`
		GuestName     string            `db:"guest_name"`
		UnitID        int64             `db:"unit_id"`
		UnitTypeID    int64             `db:"unit_type_id"`
		RatePlanID    int64             `db:"rate_plan_id"`
		ArrivalDate   date.Date         `db:"arrival_date"`
		DepartureDate date.Date         `db:"departure_date"`
		Adults        int               `db:"adults"`
		Children      int               `db:"children"`
		Status        models.StayStatus `db:"status"`
		TotalAmount   numeric.Decimal   `db:"total_amount"`
		FolioBalance  numeric.Decimal   `db:"folio_balance"`
	}

	rows, err := db.Select[stayRow](ctx, `
		select
			s.id, s.reference, s.short_code, g.name as guest_name,
			s.unit_id, s.unit_type_id, s.rate_plan_id,
			s.arrival_date, s.departure_date, s.adults, s.children, s.status, s.day_use_start, s.day_use_end,
			coalesce(s.day_use_amount, (select sum(sn.amount) from stay_nights sn where sn.stay_id = s.id), 0) as total_amount,
			coalesce((
				select sum(fl.amount)
				from folios f
				join folio_lines fl on fl.folio_id = f.id
				where f.stay_id = s.id and f.status <> 'voided'
			), 0) as folio_balance
		from stays s
		join guests g on g.id = s.guest_id
		where s.property_id = ?
		  and s.unit_id is not null
		  and s.status in ('confirmed', 'checked_in', 'checked_out')
		  and s.arrival_date < ?
		  and (s.departure_date > ? or s.stay_type = 'day_use' and s.arrival_date >= ?)
		order by s.arrival_date asc, s.id asc
	`, prop.ID, end, start, start)
	if err != nil {
		return nil, err
	}

	out := make([]CalendarStay, len(rows))
	for i, r := range rows {
		bal := r.FolioBalance.Round(2)
		label := ""
		if r.DayUseStart != nil {
			label = fmt.Sprintf("Day use · %s–%s", models.ClockLabel(*r.DayUseStart), models.ClockLabel(*r.DayUseEnd))
		}
		out[i] = CalendarStay{
			DayUseLabel: label, DayUseStart: r.DayUseStart, DayUseEnd: r.DayUseEnd,
			ID: r.ID, Reference: r.Reference, ShortCode: r.ShortCode, GuestName: r.GuestName,
			UnitID: r.UnitID, UnitTypeID: r.UnitTypeID, RatePlanID: r.RatePlanID,
			ArrivalDate: r.ArrivalDate.String(), DepartureDate: r.DepartureDate.String(),
			Nights: r.ArrivalDate.DaysUntil(r.DepartureDate), Adults: r.Adults, Children: r.Children,
			Status: r.Status.Badge(), TotalAmount: r.TotalAmount.Round(2).String(),
			FolioBalance: bal.String(), BalanceDue: bal.Sign() > 0,
			CanEdit:      label == "" && (r.Status == models.StayConfirmed || r.Status == models.StayCheckedIn),
			CanDragStart: label == "" && r.Status == models.StayConfirmed,
			StayURL:      fmt.Sprintf("/p/%s/stays/%d", prop.Code, r.ID),
			FolioURL:     fmt.Sprintf("/p/%s/stays/%d/folio", prop.Code, r.ID),
		}
	}
	return out, nil
}

func loadCalendarBlocks(ctx context.Context, propertyID int64, start, lastNight date.Date) ([]CalendarBlock, error) {
	rows, err := db.Select[models.UnitBlock](ctx, `
		select * from unit_blocks
		where property_id = ? and completed_at is null
		  and starts_on <= ? and ends_on >= ?
		order by starts_on asc, id asc
	`, propertyID, lastNight, start)
	if err != nil {
		return nil, err
	}
	out := make([]CalendarBlock, len(rows))
	for i, b := range rows {
		notes := ""
		if b.Notes != nil {
			notes = *b.Notes
		}
		out[i] = CalendarBlock{
			ID: b.ID, UnitID: b.UnitID, Reason: string(b.Reason), Label: b.Reason.Label(),
			Notes: notes, StartsOn: b.StartsOn.String(), EndsOn: b.EndsOn.String(),
		}
	}
	return out, nil
}

func loadCalendarRates(ctx context.Context, propertyID int64, start, end date.Date) ([]CalendarRateMap, error) {
	plans, err := model.Query[models.RatePlan]().WhereEq("property_id", propertyID).WhereEq("active", true).WhereNull("archived_at").OrderBy("position").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	daily, err := db.Select[models.DailyRate](ctx, `
		select * from daily_rates
		where property_id = ? and date >= ? and date < ?
	`, propertyID, start, end)
	if err != nil {
		return nil, err
	}
	byKey := map[string]models.DailyRate{}
	for _, r := range daily {
		byKey[fmt.Sprintf("%d:%d:%s", r.RatePlanID, r.UnitTypeID, r.Date.String())] = r
	}

	out := make([]CalendarRateMap, 0, len(plans))
	for _, p := range plans {
		linkedIDs, err := db.Select[int64](ctx, "select unit_type_id from rate_plan_unit_types where rate_plan_id = ?", p.ID)
		if err != nil {
			return nil, err
		}
		if len(linkedIDs) == 0 && p.UnitTypeID > 0 {
			linkedIDs = []int64{p.UnitTypeID}
		}
		rateMap := make(map[int64]map[string]*string, len(linkedIDs))
		for _, utID := range linkedIDs {
			perDay := map[string]*string{}
			for d := start; d.Before(end); d = d.AddDays(1) {
				ds := d.String()
				if dr, ok := byKey[fmt.Sprintf("%d:%d:%s", p.ID, utID, ds)]; ok {
					if !dr.StopSell && dr.Amount != nil {
						s := dr.Amount.Round(2).String()
						perDay[ds] = &s
					}
					continue
				}
				if p.NightlyRate.Sign() > 0 {
					s := p.NightlyRate.Round(2).String()
					perDay[ds] = &s
				}
			}
			rateMap[utID] = perDay
		}
		out = append(out, CalendarRateMap{PlanID: p.ID, PlanName: p.Name, Rates: rateMap})
	}
	return out, nil
}

func buildCalendarOccupancy(ctx context.Context, propertyID int64, unitTypes []CalendarOption, start, end date.Date) ([]CalendarDayOccupancy, error) {
	ids := make([]int64, len(unitTypes))
	for i, ut := range unitTypes {
		ids[i] = ut.ID
	}
	availMap, err := inventory.UnitTypeAvailability(ctx, propertyID, ids, start, end)
	if err != nil {
		return nil, err
	}

	days := start.DaysUntil(end)
	out := make([]CalendarDayOccupancy, days)
	for i := range days {
		d := start.AddDays(i)
		var total, blocked, booked, avail int
		for _, id := range ids {
			if i < len(availMap[id]) {
				total += availMap[id][i].Total
				blocked += availMap[id][i].Blocked
				booked += availMap[id][i].Booked
				avail += availMap[id][i].Available
			}
		}
		sellable := max(0, total-blocked)
		pct := 0
		if sellable > 0 {
			pct = min(100, (booked*100)/sellable)
		}
		out[i] = CalendarDayOccupancy{
			Date: d.String(), Occupied: booked, Blocked: blocked, Total: sellable, Available: avail, OccupancyPct: pct,
		}
	}
	return out, nil
}
