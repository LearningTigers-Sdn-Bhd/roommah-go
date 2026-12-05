package actions

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/date"

	"app/actions/core"
	"app/models"
)

type OwnerCalendarCell struct {
	Date  string                 `json:"date"`
	State models.OwnerNightState `json:"state"`
}

type OwnerCalendarRow struct {
	UnitID       int64               `json:"unitId"`
	UnitName     string              `json:"unitName"`
	UnitTypeName string              `json:"unitTypeName"`
	Cells        []OwnerCalendarCell `json:"cells"`
}

type OwnerCalendarView struct {
	Month string             `json:"month"`
	Days  []string           `json:"days"`
	Rows  []OwnerCalendarRow `json:"rows"`
	Today string             `json:"today"`
}

func LoadOwnerCalendar(ctx context.Context, prop *models.Property, scope OwnerPortalScope, monthParam string) (OwnerCalendarView, error) {
	monthDate, err := parsePortalMonth(prop.BusinessDate, monthParam)
	if err != nil {
		return OwnerCalendarView{}, err
	}
	firstDay := core.MonthStart(monthDate)
	lastDay := monthEnd(monthDate)

	slices, err := LoadOwnerPeriodSlices(ctx, scope)
	if err != nil {
		return OwnerCalendarView{}, err
	}
	nights, err := queryOwnerNightsInRange(ctx, scope, firstDay, lastDay, nil)
	if err != nil {
		return OwnerCalendarView{}, err
	}
	blocks, err := queryOwnerBlocksInRange(ctx, scope, firstDay, lastDay)
	if err != nil {
		return OwnerCalendarView{}, err
	}

	booked := map[string]bool{}
	for _, n := range nights {
		booked[fmt.Sprintf("%d:%s", n.UnitID, n.Date.String())] = true
	}
	blockReason := map[string]models.UnitBlockReason{}
	for _, b := range blocks {
		for d := b.StartsOn; !d.After(b.EndsOn); d = d.AddDays(1) {
			if !d.Before(firstDay) && !d.After(lastDay) {
				k := fmt.Sprintf("%d:%s", b.UnitID, d.String())
				if b.Reason == models.BlockOwnerUse || blockReason[k] == "" {
					blockReason[k] = b.Reason
				}
			}
		}
	}

	var days []string
	for d := firstDay; !d.After(lastDay); d = d.AddDays(1) {
		days = append(days, d.String())
	}

	return OwnerCalendarView{
		Month: firstDay.Format("2006-01"),
		Days:  days,
		Rows:  buildOwnerCalendarRows(slices, firstDay, lastDay, booked, blockReason),
		Today: prop.BusinessDate.String(),
	}, nil
}

func buildOwnerCalendarRows(
	slices []OwnerPeriodSlice,
	firstDay, lastDay date.Date,
	booked map[string]bool,
	blockReason map[string]models.UnitBlockReason,
) []OwnerCalendarRow {
	byUnit := map[int64][]OwnerPeriodSlice{}
	var unitOrder []int64
	for _, s := range slices {
		if s.StartsOn.After(lastDay) || (s.EndsOn != nil && s.EndsOn.Before(firstDay)) {
			continue
		}
		if _, seen := byUnit[s.UnitID]; !seen {
			unitOrder = append(unitOrder, s.UnitID)
		}
		byUnit[s.UnitID] = append(byUnit[s.UnitID], s)
	}

	rows := make([]OwnerCalendarRow, 0, len(unitOrder))
	for _, uid := range unitOrder {
		uSlices := byUnit[uid]
		cells := make([]OwnerCalendarCell, 0, 31)
		for d := firstDay; !d.After(lastDay); d = d.AddDays(1) {
			owned := false
			for _, s := range uSlices {
				if s.Covers(d) {
					owned = true
					break
				}
			}
			k := fmt.Sprintf("%d:%s", uid, d.String())
			state := models.OwnerNightFree
			switch {
			case !owned:
				state = models.OwnerNightNotOwned
			case booked[k]:
				state = models.OwnerNightBooked
			case blockReason[k] == models.BlockOwnerUse:
				state = models.OwnerNightOwnerStay
			case blockReason[k] != "":
				state = models.OwnerNightBlocked
			}
			cells = append(cells, OwnerCalendarCell{Date: d.String(), State: state})
		}
		rows = append(rows, OwnerCalendarRow{
			UnitID:       uid,
			UnitName:     uSlices[0].UnitName,
			UnitTypeName: uSlices[0].UnitTypeName,
			Cells:        cells,
		})
	}
	return rows
}

func parsePortalMonth(today date.Date, raw string) (date.Date, error) {
	cur := core.MonthStart(today)
	if strings.TrimSpace(raw) == "" {
		return cur, nil
	}
	t, err := time.Parse("2006-01", strings.TrimSpace(raw))
	if err != nil {
		return date.Date{}, ErrOwnerInvalidMonth
	}
	chosen := date.Date{Year: t.Year(), Month: t.Month(), Day: 1}
	minMonth := cur.AddMonths(-24)
	maxMonth := cur.AddMonths(12)
	if chosen.Before(minMonth) || chosen.After(maxMonth) {
		return date.Date{}, ErrOwnerInvalidMonth
	}
	return chosen, nil
}
