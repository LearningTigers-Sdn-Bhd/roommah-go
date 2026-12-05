package operations

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/inventory"
	"app/actions/ledger"
	"app/models"
)

func buildTonightOccupancy(ctx context.Context, prop *models.Property, biz date.Date) (DashboardTonight, error) {
	types, err := model.Query[models.UnitType]().WhereEq("property_id", prop.ID).WhereNull("archived_at").Get(ctx)
	if err != nil {
		return DashboardTonight{}, err
	}
	typeIDs := make([]int64, len(types))
	for i, ut := range types {
		typeIDs[i] = ut.ID
	}

	availMap, err := inventory.UnitTypeAvailability(ctx, prop.ID, typeIDs, biz, biz.AddDays(7))
	if err != nil {
		return DashboardTonight{}, err
	}

	forecast := make([]DashboardNightPoint, 7)
	for offset := range 7 {
		forecast[offset] = summarizeNightPoint(biz.AddDays(offset), typeIDs, availMap, offset)
	}

	tonight := DashboardTonight{Forecast: forecast}
	if len(forecast) > 0 {
		var totalAll, blockedAll int
		for _, id := range typeIDs {
			if len(availMap[id]) > 0 {
				totalAll += availMap[id][0].Total
				blockedAll += availMap[id][0].Blocked
			}
		}
		tonight.Occupied = forecast[0].Occupied
		tonight.Blocked = blockedAll
		tonight.Available = forecast[0].Available
		tonight.Total = totalAll
		tonight.OccupancyPct = forecast[0].OccupancyPct
	}
	return tonight, nil
}

func summarizeNightPoint(d date.Date, typeIDs []int64, availMap map[int64][]inventory.NightAvailability, offset int) DashboardNightPoint {
	var total, blocked, booked, avail int
	for _, id := range typeIDs {
		nights := availMap[id]
		if offset < len(nights) {
			total += nights[offset].Total
			blocked += nights[offset].Blocked
			booked += nights[offset].Booked
			avail += nights[offset].Available
		}
	}
	sellable := max(0, total-blocked)
	pct := 0
	if sellable > 0 {
		pct = min(100, (booked*100)/sellable)
	}
	return DashboardNightPoint{
		Date: d.String(), Label: d.Format("Mon 2"),
		Occupied: booked, Available: avail, Total: sellable, OccupancyPct: pct,
	}
}

func buildDashboardTodo(ctx context.Context, prop *models.Property, biz date.Date, readiness ledger.AuditReadinessReport) ([]DashboardTodoItem, int, error) {
	type stayTodoRow struct {
		ID            int64     `db:"id"`
		Reference     string    `db:"reference"`
		GuestName     string    `db:"guest_name"`
		UnitName      string    `db:"unit_name"`
		ArrivalDate   date.Date `db:"arrival_date"`
		DepartureDate date.Date `db:"departure_date"`
		Status        string    `db:"status"`
	}

	rows, err := db.Select[stayTodoRow](ctx, `
		select s.id, s.reference, g.name as guest_name, coalesce(u.name, 'Unassigned') as unit_name,
		       s.arrival_date, s.departure_date, s.status
		from stays s
		join guests g on g.id = s.guest_id
		left join units u on u.id = s.unit_id
		where s.property_id = ?
		  and (
		      (s.status = 'checked_in' and s.departure_date <= ?)
		      or (s.status = 'confirmed' and s.arrival_date <= ?)
		  )
		order by
		  case
		    when s.status = 'checked_in' and s.departure_date < ? then 1
		    when s.status = 'confirmed' then 2
		    else 3
		  end,
		  s.arrival_date asc, s.id asc
	`, prop.ID, biz, biz, biz)
	if err != nil {
		return nil, 0, err
	}

	items := make([]DashboardTodoItem, 0, len(rows)+len(readiness.Warnings))
	for _, r := range rows {
		items = append(items, todoItemFromStay(prop.Code, biz, r.ID, r.Reference, r.GuestName, r.UnitName, r.Status, r.ArrivalDate, r.DepartureDate))
	}
	for _, w := range readiness.Warnings {
		if (w.Check == "folio_open_after_check_out" || w.Check == "money_held_on_closed_booking") && w.StayID != nil {
			items = append(items, DashboardTodoItem{
				Kind: "folio", Badge: models.Badge{Value: "folio", Label: "Folio", Tone: models.ToneWarning},
				StayID: *w.StayID, Reference: w.StayRef, GuestName: w.GuestName,
				Detail: w.Detail, ActionURL: w.FolioURL, ActionLbl: "Review folio",
			})
		}
	}

	total := len(items)
	if len(items) > 15 {
		items = items[:15]
	}
	return items, total, nil
}

func todoItemFromStay(code string, biz date.Date, id int64, ref, guest, unit, status string, arr, dep date.Date) DashboardTodoItem {
	stayURL := fmt.Sprintf("/p/%s/stays/%d", code, id)
	if status == string(models.StayCheckedIn) && dep.Before(biz) {
		return DashboardTodoItem{
			Kind: "overdue", Badge: models.Badge{Value: "overdue", Label: "Overdue", Tone: models.ToneDanger},
			StayID: id, Reference: ref, GuestName: guest, UnitName: unit,
			Detail: fmt.Sprintf("Was due out %s", dep.String()), ActionURL: stayURL, ActionLbl: "Check out",
		}
	}
	if status == string(models.StayConfirmed) {
		detail := fmt.Sprintf("Arrives %s", arr.String())
		if arr.Before(biz) {
			detail = fmt.Sprintf("Late arrival (%s)", arr.String())
		}
		return DashboardTodoItem{
			Kind: "arrival", Badge: models.Badge{Value: "arrival", Label: "Arrival", Tone: models.ToneInfo},
			StayID: id, Reference: ref, GuestName: guest, UnitName: unit,
			Detail: detail, ActionURL: stayURL, ActionLbl: "Check in",
		}
	}
	return DashboardTodoItem{
		Kind: "departure", Badge: models.Badge{Value: "departure", Label: "Departure", Tone: models.ToneWarning},
		StayID: id, Reference: ref, GuestName: guest, UnitName: unit,
		Detail: fmt.Sprintf("Departs %s", dep.String()), ActionURL: stayURL, ActionLbl: "Check out",
	}
}
