package operations

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

type CleaningBedRow struct {
	ID          int64               `json:"id"`
	Label       string              `json:"label"`
	Status      models.Badge        `json:"status"`
	Moves       []models.EnumOption `json:"moves"`
	IsBlocked   bool                `json:"isBlocked"`
	StayState   string              `json:"stayState"`
	GuestName   *string             `json:"guestName"`
	GuestRemark *string             `json:"guestRemark"`
	StatusURL   string              `json:"statusUrl"`
}

type CleaningDormSummary struct {
	Occupancy        string   `json:"occupancy"`
	Movements        []string `json:"movements"`
	DirtyCount       int      `json:"dirtyCount"`
	ActiveBedCount   int      `json:"activeBedCount"`
	BookingNoteCount int      `json:"bookingNoteCount"`
	SummaryLabel     string   `json:"summaryLabel"`
}

type CleaningDormUnitRow struct {
	UnitID             int64               `json:"unitId"`
	UnitName           string              `json:"unitName"`
	UnitTypeName       string              `json:"unitTypeName"`
	HousekeepingStatus models.Badge        `json:"housekeepingStatus"`
	IsBlocked          bool                `json:"isBlocked"`
	Dorm               CleaningDormSummary `json:"dorm"`
	Beds               []CleaningBedRow    `json:"beds"`
}

type dormBedDBRow struct {
	UnitID       int64                     `db:"unit_id"`
	UnitName     string                    `db:"unit_name"`
	UnitTypeName string                    `db:"unit_type_name"`
	UnitStatus   models.HousekeepingStatus `db:"unit_status"`
	BedID        int64                     `db:"bed_id"`
	BedLabel     string                    `db:"bed_label"`
	BedStatus    models.HousekeepingStatus `db:"bed_status"`
}

type dormBedStayDBRow struct {
	BedID         int64             `db:"bed_id"`
	Status        models.StayStatus `db:"status"`
	ArrivalDate   date.Date         `db:"arrival_date"`
	DepartureDate date.Date         `db:"departure_date"`
	GuestName     string            `db:"guest_name"`
	Remark        *string           `db:"remark"`
}

type dormBlockDBRow struct {
	UnitID int64  `db:"unit_id"`
	BedID  *int64 `db:"bed_id"`
}

func loadCleaningDormUnits(ctx context.Context, prop *models.Property, canUpdate, canInspect bool) ([]CleaningDormUnitRow, error) {
	bedRows, err := db.Select[dormBedDBRow](ctx, `
		select u.id as unit_id, u.name as unit_name, ut.name as unit_type_name,
			u.housekeeping_status as unit_status,
			b.id as bed_id, b.label as bed_label, b.housekeeping_status as bed_status
		from units u
		join unit_types ut on ut.id = u.unit_type_id
		join beds b on b.unit_id = u.id and b.archived_at is null
		where u.property_id = ? and ut.sell_unit = 'bed'
			and u.status = 'available' and u.archived_at is null
		order by u.position asc, u.id asc, b.position asc, b.id asc
	`, prop.ID)
	if err != nil || len(bedRows) == 0 {
		return []CleaningDormUnitRow{}, err
	}
	stayRows, err := loadDormBedStaysForDate(ctx, prop.ID, prop.BusinessDate)
	if err != nil {
		return nil, err
	}
	blockRows, err := loadDormBlocksForDate(ctx, prop.ID, prop.BusinessDate)
	if err != nil {
		return nil, err
	}
	return assembleCleaningDormUnits(prop.Code, prop.BusinessDate, bedRows, stayRows, blockRows, canUpdate, canInspect), nil
}

func loadDormBedStaysForDate(ctx context.Context, propertyID int64, biz date.Date) ([]dormBedStayDBRow, error) {
	return db.Select[dormBedStayDBRow](ctx, `
		select distinct s.bed_id, s.status, s.arrival_date, s.departure_date,
			g.name as guest_name, sr.body as remark
		from stays s
		join guests g on g.id = s.guest_id
		left join stay_remarks sr on sr.stay_id = s.id and sr.kind = 'housekeeping'
		where s.property_id = ?
			and s.bed_id is not null
			and s.status in ('confirmed', 'checked_in', 'checked_out')
			and s.arrival_date <= ?
			and s.departure_date >= ?
		order by s.bed_id asc, s.arrival_date asc
	`, propertyID, biz, biz)
}

func loadDormBlocksForDate(ctx context.Context, propertyID int64, biz date.Date) ([]dormBlockDBRow, error) {
	return db.Select[dormBlockDBRow](ctx, `
		select ub.unit_id, ub.bed_id
		from unit_blocks ub
		join units u on u.id = ub.unit_id
		join unit_types ut on ut.id = u.unit_type_id
		where ub.property_id = ? and ut.sell_unit = 'bed'
			and ub.completed_at is null and ub.starts_on <= ? and ub.ends_on >= ?
	`, propertyID, biz, biz)
}

func assembleCleaningDormUnits(
	code string,
	biz date.Date,
	bedRows []dormBedDBRow,
	stayRows []dormBedStayDBRow,
	blockRows []dormBlockDBRow,
	canUpdate, canInspect bool,
) []CleaningDormUnitRow {
	staysByBed := map[int64][]dormBedStayDBRow{}
	for _, s := range stayRows {
		staysByBed[s.BedID] = append(staysByBed[s.BedID], s)
	}
	unitBlocked, bedBlocked := indexDormBlocks(blockRows)

	var out []CleaningDormUnitRow
	for i := 0; i < len(bedRows); {
		unitID := bedRows[i].UnitID
		j := i + 1
		for j < len(bedRows) && bedRows[j].UnitID == unitID {
			j++
		}
		out = append(out, buildSingleCleaningDormUnit(code, biz, bedRows[i:j], staysByBed, unitBlocked[unitID], bedBlocked, canUpdate, canInspect))
		i = j
	}
	return out
}

func indexDormBlocks(rows []dormBlockDBRow) (map[int64]bool, map[int64]bool) {
	unitBlocked := map[int64]bool{}
	bedBlocked := map[int64]bool{}
	for _, r := range rows {
		if r.BedID == nil {
			unitBlocked[r.UnitID] = true
		} else {
			bedBlocked[*r.BedID] = true
		}
	}
	return unitBlocked, bedBlocked
}

func buildSingleCleaningDormUnit(
	code string,
	biz date.Date,
	rows []dormBedDBRow,
	staysByBed map[int64][]dormBedStayDBRow,
	isUnitBlocked bool,
	bedBlocked map[int64]bool,
	canUpdate, canInspect bool,
) CleaningDormUnitRow {
	first := rows[0]
	beds := make([]CleaningBedRow, 0, len(rows))
	var tonightCount, dirtyCount, inspectedCount, noteCount int
	var dueOut, arriving, inHouse, checkedOut int

	for _, r := range rows {
		blocked := isUnitBlocked || bedBlocked[r.BedID]
		if r.BedStatus == models.HousekeepingDirty {
			dirtyCount++
		} else if r.BedStatus == models.HousekeepingInspected {
			inspectedCount++
		}
		state, guestName, remark := resolveBedStayState(biz, staysByBed[r.BedID], &tonightCount, &dueOut, &arriving, &inHouse, &checkedOut)
		if remark != nil && *remark != "" {
			noteCount++
		}
		moves := []models.EnumOption{}
		if canUpdate && !blocked {
			moves = r.BedStatus.MovesFor(canInspect)
		}
		beds = append(beds, CleaningBedRow{
			ID:          r.BedID,
			Label:       r.BedLabel,
			Status:      r.BedStatus.Badge(),
			Moves:       moves,
			IsBlocked:   blocked,
			StayState:   state,
			GuestName:   guestName,
			GuestRemark: remark,
			StatusURL:   fmt.Sprintf("/p/%s/cleaning/units/%d/beds/%d/status", code, r.UnitID, r.BedID),
		})
	}

	return CleaningDormUnitRow{
		UnitID:             first.UnitID,
		UnitName:           first.UnitName,
		UnitTypeName:       first.UnitTypeName,
		HousekeepingStatus: first.UnitStatus.Badge(),
		IsBlocked:          isUnitBlocked,
		Dorm:               buildDormSummary(len(rows), tonightCount, dirtyCount, inspectedCount, noteCount, dueOut, arriving, inHouse, checkedOut),
		Beds:               beds,
	}
}

func resolveBedStayState(
	biz date.Date,
	stays []dormBedStayDBRow,
	tonight, dueOut, arriving, inHouse, checkedOut *int,
) (string, *string, *string) {
	state := "Empty"
	var guestName *string
	var remark *string
	for _, s := range stays {
		switch {
		case s.Status == models.StayCheckedIn && s.DepartureDate == biz:
			*dueOut++
			state, guestName, remark = "Due out", new(s.GuestName), s.Remark
		case s.Status == models.StayConfirmed && s.ArrivalDate == biz:
			*arriving++
			*tonight++
			if state == "Empty" {
				state, guestName, remark = "Arriving", new(s.GuestName), s.Remark
			}
		case s.Status == models.StayCheckedIn && s.ArrivalDate.Before(biz) && s.DepartureDate.After(biz):
			*inHouse++
			*tonight++
			state, guestName, remark = "In house", new(s.GuestName), s.Remark
		case s.Status == models.StayCheckedIn && s.ArrivalDate == biz && s.DepartureDate.After(biz):
			*inHouse++
			*tonight++
			state, guestName, remark = "In house", new(s.GuestName), s.Remark
		case s.Status == models.StayCheckedOut && s.DepartureDate == biz:
			*checkedOut++
			if state == "Empty" {
				state, guestName, remark = "Checked out", new(s.GuestName), s.Remark
			}
		}
	}
	return state, guestName, remark
}

func buildDormSummary(total, tonight, dirty, inspected, notes, dueOut, arriving, inHouse, checkedOut int) CleaningDormSummary {
	bedWord := "beds"
	if total == 1 {
		bedWord = "bed"
	}
	occupancy := fmt.Sprintf("%d of %d %s tonight", tonight, total, bedWord)
	movements := make([]string, 0, 4)
	if dueOut > 0 {
		movements = append(movements, fmt.Sprintf("%d Due out", dueOut))
	}
	if arriving > 0 {
		movements = append(movements, fmt.Sprintf("%d Arriving", arriving))
	}
	if inHouse > 0 {
		movements = append(movements, fmt.Sprintf("%d In house", inHouse))
	}
	if checkedOut > 0 {
		movements = append(movements, fmt.Sprintf("%d Checked out", checkedOut))
	}
	label := fmt.Sprintf("%d %s ready", total, bedWord)
	if dirty > 0 {
		label = fmt.Sprintf("%d of %d %s dirty", dirty, total, bedWord)
	} else if total > 0 && inspected == total {
		label = fmt.Sprintf("%d %s inspected", total, bedWord)
	}
	if notes == 1 {
		label += ", 1 booking note"
	} else if notes > 1 {
		label += fmt.Sprintf(", %d booking notes", notes)
	}
	return CleaningDormSummary{
		Occupancy:        occupancy,
		Movements:        movements,
		DirtyCount:       dirty,
		ActiveBedCount:   total,
		BookingNoteCount: notes,
		SummaryLabel:     label,
	}
}
