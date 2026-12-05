package actions

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

type OwnerStayRow struct {
	StayID       int64        `json:"stayId"`
	UnitID       int64        `json:"unitId"`
	UnitName     string       `json:"unitName"`
	UnitTypeName string       `json:"unitTypeName"`
	FirstNight   string       `json:"firstNight"`
	LastNight    string       `json:"lastNight"`
	Nights       int          `json:"nights"`
	Guests       string       `json:"guests"`
	Status       models.Badge `json:"status"`
	Source       *string      `json:"source"`
	Amount       *string      `json:"amount"`
}

type OwnerStayNightView struct {
	Date         string  `json:"date"`
	UnitName     string  `json:"unitName"`
	SharePercent string  `json:"sharePercent"`
	Amount       *string `json:"amount"`
}

type OwnerStayDetailView struct {
	StayID       int64                `json:"stayId"`
	UnitName     string               `json:"unitName"`
	UnitTypeName string               `json:"unitTypeName"`
	FirstNight   string               `json:"firstNight"`
	LastNight    string               `json:"lastNight"`
	NightsCount  int                  `json:"nightsCount"`
	Guests       string               `json:"guests"`
	Status       models.Badge         `json:"status"`
	Source       *string              `json:"source"`
	ShowAmounts  bool                 `json:"showAmounts"`
	Currency     string               `json:"currency"`
	TotalAmount  *string              `json:"totalAmount"`
	Nights       []OwnerStayNightView `json:"nights"`
}

type OwnerStaysPage struct {
	Rows        []OwnerStayRow   `json:"rows"`
	Units       []UnitOptionView `json:"units"`
	From        string           `json:"from"`
	To          string           `json:"to"`
	UnitID      *int64           `json:"unitId"`
	Page        int              `json:"page"`
	TotalPages  int              `json:"totalPages"`
	Total       int              `json:"total"`
	ShowAmounts bool             `json:"showAmounts"`
	Currency    string           `json:"currency"`
}

type ownerNightQueryRow struct {
	StayID       int64             `db:"stay_id"`
	PeriodID     int64             `db:"period_id"`
	UnitID       int64             `db:"unit_id"`
	UnitName     string            `db:"unit_name"`
	UnitTypeName string            `db:"unit_type_name"`
	Date         date.Date         `db:"date"`
	Amount       numeric.Decimal   `db:"amount"`
	Adults       int               `db:"adults"`
	Children     int               `db:"children"`
	Status       models.StayStatus `db:"status"`
	SourceName   *string           `db:"source_name"`
	SharePercent numeric.Decimal   `db:"share_percent"`
}

func LoadOwnerStays(ctx context.Context, prop *models.Property, scope OwnerPortalScope, from, to date.Date, unitFilterID *int64, page int) (OwnerStaysPage, error) {
	if to.Before(from) || from.DaysUntil(to) > 366 {
		return OwnerStaysPage{}, ErrOwnerDateRangeTooLong
	}
	slices, err := LoadOwnerPeriodSlices(ctx, scope)
	if err != nil {
		return OwnerStaysPage{}, err
	}
	ownedUnits := uniqueUnitOptions(slices)
	if unitFilterID != nil && !hasUnitOption(ownedUnits, *unitFilterID) {
		return OwnerStaysPage{}, ErrOwnerScopeNotFound
	}
	setting, err := core.EnsurePropertySettings(ctx, prop.ID)
	if err != nil {
		return OwnerStaysPage{}, err
	}
	nights, err := queryOwnerNightsInRange(ctx, scope, from, to, unitFilterID)
	if err != nil {
		return OwnerStaysPage{}, err
	}

	allRows := groupOwnerStayRows(nights, setting.UnitOwnerShowAmounts, true)
	const perPage = 25
	if page < 1 {
		page = 1
	}
	total := len(allRows)
	totalPages := max(1, (total+perPage-1)/perPage)
	start := min((page-1)*perPage, total)
	end := min(start+perPage, total)

	return OwnerStaysPage{
		Rows:        allRows[start:end],
		Units:       ownedUnits,
		From:        from.String(),
		To:          to.String(),
		UnitID:      unitFilterID,
		Page:        page,
		TotalPages:  totalPages,
		Total:       total,
		ShowAmounts: setting.UnitOwnerShowAmounts,
		Currency:    prop.Currency,
	}, nil
}

func LoadOwnerStayDetail(ctx context.Context, prop *models.Property, scope OwnerPortalScope, stayID int64) (OwnerStayDetailView, error) {
	// Query strictly through ownership shares & date window; never select guest PII, notes, or reservation code.
	nights, err := db.Select[ownerNightQueryRow](ctx, `
		select s.id as stay_id, p.id as period_id, sn.unit_id, u.name as unit_name, ut.name as unit_type_name,
		       sn.date, sn.amount, s.adults, s.children, s.status,
		       bs.name as source_name, sh.share_percent
		from stay_nights sn
		join stays s on s.id = sn.stay_id
		join unit_ownership_periods p on p.property_id = s.property_id and p.unit_id = sn.unit_id
		     and sn.date >= p.starts_on and (p.ends_on is null or sn.date <= p.ends_on)
		join unit_ownership_shares sh on sh.period_id = p.id and sh.unit_owner_id = ?
		join units u on u.id = sn.unit_id
		join unit_types ut on ut.id = u.unit_type_id
		left join booking_sources bs on bs.id = s.booking_source_id and bs.property_id = s.property_id
		where s.property_id = ? and s.id = ?
		  and s.status in ('confirmed', 'checked_in', 'checked_out')
		  and sn.unit_id is not null
		order by sn.date asc
	`, scope.OwnerID, scope.PropertyID, stayID)
	if err != nil {
		return OwnerStayDetailView{}, err
	}
	if len(nights) == 0 {
		return OwnerStayDetailView{}, ErrOwnerScopeNotFound
	}

	setting, err := core.EnsurePropertySettings(ctx, prop.ID)
	if err != nil {
		return OwnerStayDetailView{}, err
	}

	var totalCents int64
	nightViews := make([]OwnerStayNightView, 0, len(nights))
	for _, n := range nights {
		cents := ownerShareOfNightCents(n)
		totalCents += cents
		var amt *string
		if setting.UnitOwnerShowAmounts {
			v := core.CentsToDecimal(cents).String()
			amt = &v
		}
		nightViews = append(nightViews, OwnerStayNightView{
			Date:         n.Date.String(),
			UnitName:     n.UnitName,
			SharePercent: n.SharePercent.Round(2).String(),
			Amount:       amt,
		})
	}

	first, last := nights[0], nights[len(nights)-1]
	var totalStr *string
	if setting.UnitOwnerShowAmounts {
		v := core.CentsToDecimal(totalCents).String()
		totalStr = &v
	}

	return OwnerStayDetailView{
		StayID: first.StayID, UnitName: first.UnitName, UnitTypeName: first.UnitTypeName,
		FirstNight: first.Date.String(), LastNight: last.Date.String(), NightsCount: len(nights),
		Guests: formatOwnerGuestCounts(first.Adults, first.Children), Status: first.Status.Badge(),
		Source: first.SourceName, ShowAmounts: setting.UnitOwnerShowAmounts,
		Currency: prop.Currency, TotalAmount: totalStr, Nights: nightViews,
	}, nil
}

func loadOwnerUpcomingStays(ctx context.Context, prop *models.Property, scope OwnerPortalScope, unitFilterID *int64, limit int, showAmounts bool) ([]OwnerStayRow, error) {
	nights, err := queryOwnerNightsInRange(ctx, scope, prop.BusinessDate, prop.BusinessDate.AddDays(365), unitFilterID)
	if err != nil {
		return nil, err
	}
	rows := groupOwnerStayRows(nights, showAmounts, false)
	if len(rows) > limit {
		rows = rows[:limit]
	}
	return rows, nil
}

func queryOwnerNightsInRange(ctx context.Context, scope OwnerPortalScope, from, to date.Date, unitFilterID *int64) ([]ownerNightQueryRow, error) {
	query := `
		select s.id as stay_id, p.id as period_id, sn.unit_id, u.name as unit_name, ut.name as unit_type_name,
		       sn.date, sn.amount, s.adults, s.children, s.status,
		       bs.name as source_name, sh.share_percent
		from stay_nights sn
		join stays s on s.id = sn.stay_id
		join unit_ownership_periods p on p.property_id = s.property_id and p.unit_id = sn.unit_id
		     and sn.date >= p.starts_on and (p.ends_on is null or sn.date <= p.ends_on)
		join unit_ownership_shares sh on sh.period_id = p.id and sh.unit_owner_id = ?
		join units u on u.id = sn.unit_id
		join unit_types ut on ut.id = u.unit_type_id
		left join booking_sources bs on bs.id = s.booking_source_id and bs.property_id = s.property_id
		where s.property_id = ?
		  and s.status in ('confirmed', 'checked_in', 'checked_out')
		  and sn.unit_id is not null
		  and sn.date >= ? and sn.date <= ?
	`
	args := []any{scope.OwnerID, scope.PropertyID, from, to}
	if unitFilterID != nil {
		query += " and sn.unit_id = ?"
		args = append(args, *unitFilterID)
	}
	query += " order by sn.date asc, s.id asc"
	return db.Select[ownerNightQueryRow](ctx, query, args...)
}

func queryOwnerBlocksInRange(ctx context.Context, scope OwnerPortalScope, from, to date.Date) ([]models.UnitBlock, error) {
	return db.Select[models.UnitBlock](ctx, `
		select distinct ub.*
		from unit_blocks ub
		join unit_ownership_periods p on p.property_id = ub.property_id and p.unit_id = ub.unit_id
		join unit_ownership_shares sh on sh.period_id = p.id and sh.unit_owner_id = ?
		where ub.property_id = ? and ub.completed_at is null
		  and ub.starts_on <= ? and ub.ends_on >= ?
	`, scope.OwnerID, scope.PropertyID, to, from)
}

func countUpcomingOwnerArrivals(ctx context.Context, scope OwnerPortalScope, from, to date.Date) (int, error) {
	nights, err := queryOwnerNightsInRange(ctx, scope, from, to, nil)
	if err != nil {
		return 0, err
	}
	firstByStay := map[string]date.Date{}
	for _, n := range nights {
		k := fmt.Sprintf("%d:%d", n.StayID, n.UnitID)
		if cur, ok := firstByStay[k]; !ok || n.Date.Before(cur) {
			firstByStay[k] = n.Date
		}
	}
	return len(firstByStay), nil
}

func groupOwnerStayRows(nights []ownerNightQueryRow, showAmounts, newestFirst bool) []OwnerStayRow {
	type agg struct {
		row        OwnerStayRow
		totalCents int64
	}
	byKey := map[string]*agg{}
	var keys []string
	for _, n := range nights {
		k := fmt.Sprintf("%d:%d", n.StayID, n.UnitID)
		entry, ok := byKey[k]
		if !ok {
			entry = &agg{row: OwnerStayRow{
				StayID: n.StayID, UnitID: n.UnitID, UnitName: n.UnitName, UnitTypeName: n.UnitTypeName,
				FirstNight: n.Date.String(), LastNight: n.Date.String(),
				Guests: formatOwnerGuestCounts(n.Adults, n.Children),
				Status: n.Status.Badge(), Source: n.SourceName,
			}}
			byKey[k] = entry
			keys = append(keys, k)
		}
		if n.Date.String() < entry.row.FirstNight {
			entry.row.FirstNight = n.Date.String()
		}
		if n.Date.String() > entry.row.LastNight {
			entry.row.LastNight = n.Date.String()
		}
		entry.row.Nights++
		entry.totalCents += ownerShareOfNightCents(n)
	}

	rows := make([]OwnerStayRow, 0, len(keys))
	for _, k := range keys {
		entry := byKey[k]
		if showAmounts {
			s := core.CentsToDecimal(entry.totalCents).String()
			entry.row.Amount = &s
		}
		rows = append(rows, entry.row)
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].FirstNight != rows[j].FirstNight {
			if newestFirst {
				return rows[i].FirstNight > rows[j].FirstNight
			}
			return rows[i].FirstNight < rows[j].FirstNight
		}
		return rows[i].StayID < rows[j].StayID
	})
	return rows
}

func ownerShareOfNightCents(n ownerNightQueryRow) int64 {
	return core.DecimalToCents(n.Amount.Mul(n.SharePercent).Div(numeric.FromInt(100), 2))
}

func formatOwnerGuestCounts(adults, children int) string {
	parts := []string{fmt.Sprintf("%d adult", adults)}
	if adults != 1 {
		parts[0] = fmt.Sprintf("%d adults", adults)
	}
	if children == 1 {
		parts = append(parts, "1 child")
	} else if children > 1 {
		parts = append(parts, fmt.Sprintf("%d children", children))
	}
	return strings.Join(parts, ", ")
}

func uniqueUnitOptions(slices []OwnerPeriodSlice) []UnitOptionView {
	seen := map[int64]bool{}
	var out []UnitOptionView
	for _, s := range slices {
		if !seen[s.UnitID] {
			seen[s.UnitID] = true
			out = append(out, UnitOptionView{ID: s.UnitID, Name: s.UnitName, UnitTypeName: s.UnitTypeName})
		}
	}
	return out
}

func hasUnitOption(opts []UnitOptionView, unitID int64) bool {
	for _, o := range opts {
		if o.ID == unitID {
			return true
		}
	}
	return false
}
