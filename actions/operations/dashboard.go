package operations

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/actions/ledger"
	"app/models"
)

type DashboardAlert struct {
	Tone    string `json:"tone"`
	Message string `json:"message"`
	URL     string `json:"url"`
}

type DashboardCountTile struct {
	Remaining int    `json:"remaining"`
	Total     int    `json:"total"`
	URL       string `json:"url"`
}

type DashboardCleaningTile struct {
	Dirty     int    `json:"dirty"`
	ToInspect int    `json:"toInspect"`
	Blocked   int    `json:"blocked"`
	URL       string `json:"url"`
}

type DashboardMonthTile struct {
	Label         string `json:"label"`
	PostedRevenue string `json:"postedRevenue"`
	BookedNights  int    `json:"bookedNights"`
	BookedAmount  string `json:"bookedAmount"`
}

type DashboardNightPoint struct {
	Date         string `json:"date"`
	Label        string `json:"label"`
	Occupied     int    `json:"occupied"`
	Available    int    `json:"available"`
	Total        int    `json:"total"`
	OccupancyPct int    `json:"occupancyPct"`
}

type DashboardTonight struct {
	Occupied     int                   `json:"occupied"`
	Blocked      int                   `json:"blocked"`
	Available    int                   `json:"available"`
	Total        int                   `json:"total"`
	OccupancyPct int                   `json:"occupancyPct"`
	Forecast     []DashboardNightPoint `json:"forecast"`
}

type DashboardTodoItem struct {
	Kind      string       `json:"kind"`
	Badge     models.Badge `json:"badge"`
	StayID    int64        `json:"stayId"`
	Reference string       `json:"reference"`
	GuestName string       `json:"guestName"`
	UnitName  string       `json:"unitName"`
	Detail    string       `json:"detail"`
	ActionURL string       `json:"actionUrl"`
	ActionLbl string       `json:"actionLabel"`
}

type DashboardData struct {
	BusinessDate string                 `json:"businessDate"`
	Currency     string                 `json:"currency"`
	Alert        *DashboardAlert        `json:"alert"`
	Arrivals     DashboardCountTile     `json:"arrivals"`
	Departures   DashboardCountTile     `json:"departures"`
	Cleaning     *DashboardCleaningTile `json:"cleaning"`
	Month        DashboardMonthTile     `json:"month"`
	Tonight      DashboardTonight       `json:"tonight"`
	Todo         []DashboardTodoItem    `json:"todo"`
	TodoTotal    int                    `json:"todoTotal"`
}

func BuildDashboard(ctx context.Context, prop *models.Property, canViewCleaning bool) (DashboardData, error) {
	biz := prop.BusinessDate
	readiness, err := ledger.BuildAuditReadiness(ctx, prop)
	if err != nil {
		return DashboardData{}, err
	}

	arrivals, err := buildArrivalTile(ctx, prop, biz)
	if err != nil {
		return DashboardData{}, err
	}
	departures, err := buildDepartureTile(ctx, prop, biz)
	if err != nil {
		return DashboardData{}, err
	}

	var cleaning *DashboardCleaningTile
	if canViewCleaning {
		tile, err := buildCleaningTile(ctx, prop, biz)
		if err != nil {
			return DashboardData{}, err
		}
		cleaning = &tile
	}

	monthTile, err := buildMonthTile(ctx, prop, biz)
	if err != nil {
		return DashboardData{}, err
	}
	tonight, err := buildTonightOccupancy(ctx, prop, biz)
	if err != nil {
		return DashboardData{}, err
	}
	todo, todoTotal, err := buildDashboardTodo(ctx, prop, biz, readiness)
	if err != nil {
		return DashboardData{}, err
	}

	return DashboardData{
		BusinessDate: biz.String(),
		Currency:     prop.Currency,
		Alert:        buildDashboardAlert(ctx, prop, readiness),
		Arrivals:     arrivals,
		Departures:   departures,
		Cleaning:     cleaning,
		Month:        monthTile,
		Tonight:      tonight,
		Todo:         todo,
		TodoTotal:    todoTotal,
	}, nil
}

func buildDashboardAlert(ctx context.Context, prop *models.Property, readiness ledger.AuditReadinessReport) *DashboardAlert {
	auditURL := "/p/" + prop.Code + "/night-audit"
	if readiness.Status == "auditing_failed" {
		return &DashboardAlert{
			Tone:    "danger",
			Message: fmt.Sprintf("Night audit for %s did not finish. The business date did not change.", readiness.BusinessDate),
			URL:     auditURL,
		}
	}
	if readiness.BlockerCount > 0 {
		return &DashboardAlert{
			Tone:    "warning",
			Message: fmt.Sprintf("Night audit for %s has %d blocker(s) to resolve before closing.", readiness.BusinessDate, readiness.BlockerCount),
			URL:     auditURL,
		}
	}
	if behind, days := businessDateBehindLocal(ctx, prop); behind && days > 1 {
		return &DashboardAlert{
			Tone:    "warning",
			Message: fmt.Sprintf("Business date is %s (%d days behind). Run the night audit to catch up.", prop.BusinessDate.String(), days),
			URL:     auditURL,
		}
	}
	return nil
}

func businessDateBehindLocal(ctx context.Context, prop *models.Property) (bool, int) {
	tz, err := db.SelectOne[string](ctx, "select time_zone from property_settings where property_id = ?", prop.ID)
	if err != nil || tz == "" {
		tz = "Asia/Kuala_Lumpur"
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return false, 0
	}
	today := date.TodayIn(ctx, loc)
	if prop.BusinessDate.Before(today) {
		return true, prop.BusinessDate.DaysUntil(today)
	}
	return false, 0
}

func buildArrivalTile(ctx context.Context, prop *models.Property, biz date.Date) (DashboardCountTile, error) {
	type counts struct {
		Remaining int `db:"remaining"`
		Total     int `db:"total"`
	}
	row, err := db.SelectOne[counts](ctx, `
		select
			coalesce(sum(case when status = 'confirmed' then 1 else 0 end), 0)::int as remaining,
			count(*)::int as total
		from stays
		where property_id = ? and arrival_date = ? and status in ('confirmed', 'checked_in')
	`, prop.ID, biz)
	if err != nil {
		return DashboardCountTile{}, err
	}
	return DashboardCountTile{
		Remaining: row.Remaining,
		Total:     row.Total,
		URL:       "/p/" + prop.Code + "/operations?tab=arrivals",
	}, nil
}

func buildDepartureTile(ctx context.Context, prop *models.Property, biz date.Date) (DashboardCountTile, error) {
	type counts struct {
		Remaining int `db:"remaining"`
		Total     int `db:"total"`
	}
	row, err := db.SelectOne[counts](ctx, `
		select
			coalesce(sum(case when status = 'checked_in' then 1 else 0 end), 0)::int as remaining,
			count(*)::int as total
		from stays
		where property_id = ? and departure_date = ? and status in ('checked_in', 'checked_out')
	`, prop.ID, biz)
	if err != nil {
		return DashboardCountTile{}, err
	}
	return DashboardCountTile{
		Remaining: row.Remaining,
		Total:     row.Total,
		URL:       "/p/" + prop.Code + "/operations?tab=departures",
	}, nil
}

func buildCleaningTile(ctx context.Context, prop *models.Property, biz date.Date) (DashboardCleaningTile, error) {
	type counts struct {
		Dirty     int `db:"dirty"`
		ToInspect int `db:"to_inspect"`
		Blocked   int `db:"blocked"`
	}
	row, err := db.SelectOne[counts](ctx, `
		select
			coalesce(sum(case when not is_blocked and housekeeping_status = 'dirty' then 1 else 0 end), 0)::int as dirty,
			coalesce(sum(case when not is_blocked and housekeeping_status = 'clean' then 1 else 0 end), 0)::int as to_inspect,
			coalesce(sum(case when is_blocked then 1 else 0 end), 0)::int as blocked
		from (
			select
				u.housekeeping_status,
				exists(
					select 1 from unit_blocks ub
					where ub.unit_id = u.id and ub.completed_at is null
					  and ub.starts_on <= ? and ub.ends_on >= ?
				) as is_blocked
			from units u
			where u.property_id = ? and u.archived_at is null
		) sub
	`, biz, biz, prop.ID)
	if err != nil {
		return DashboardCleaningTile{}, err
	}
	return DashboardCleaningTile{
		Dirty:     row.Dirty,
		ToInspect: row.ToInspect,
		Blocked:   row.Blocked,
		URL:       "/p/" + prop.Code + "/cleaning",
	}, nil
}

func buildMonthTile(ctx context.Context, prop *models.Property, biz date.Date) (DashboardMonthTile, error) {
	monthStart := date.Date{Year: biz.Year, Month: biz.Month, Day: 1}
	nextMonthStart := monthStart.AddMonths(1)

	posted, err := db.SelectOne[numeric.Decimal](ctx, `
		select coalesce(sum(fl.amount), 0)
		from folio_lines fl
		join folios f on f.id = fl.folio_id
		where f.property_id = ? and f.status <> 'voided'
		  and fl.kind = 'charge'
		  and fl.posting_date >= ? and fl.posting_date <= ?
	`, prop.ID, monthStart, biz)
	if err != nil {
		return DashboardMonthTile{}, err
	}

	type bookedRow struct {
		Nights int             `db:"nights"`
		Amount numeric.Decimal `db:"amount"`
	}
	booked, err := db.SelectOne[bookedRow](ctx, `
		select count(*)::int as nights, coalesce(sum(sn.amount), 0) as amount
		from stay_nights sn
		join stays s on s.id = sn.stay_id
		where s.property_id = ?
		  and s.status in ('confirmed', 'checked_in', 'checked_out')
		  and sn.date >= ? and sn.date < ?
	`, prop.ID, monthStart, nextMonthStart)
	if err != nil {
		return DashboardMonthTile{}, err
	}

	return DashboardMonthTile{
		Label:         biz.Format("January 2006"),
		PostedRevenue: posted.Round(2).String(),
		BookedNights:  booked.Nights,
		BookedAmount:  booked.Amount.Round(2).String(),
	}, nil
}
