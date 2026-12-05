package operations

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/models"
)

type OperationStayRow struct {
	ID            int64        `json:"id"`
	Reference     string       `json:"reference"`
	GuestName     string       `json:"guestName"`
	GuestPhone    *string      `json:"guestPhone"`
	UnitName      string       `json:"unitName"`
	UnitTypeName  string       `json:"unitTypeName"`
	UnitCleaning  string       `json:"unitCleaning"`
	ArrivalDate   string       `json:"arrivalDate"`
	DepartureDate string       `json:"departureDate"`
	Nights        int          `json:"nights"`
	Adults        int          `json:"adults"`
	Children      int          `json:"children"`
	Status        models.Badge `json:"status"`
	FolioBalance  string       `json:"folioBalance"`
	Overdue       bool         `json:"overdue"`
	CanCheckIn    bool         `json:"canCheckIn"`
	CanCheckOut   bool         `json:"canCheckOut"`
	StayURL       string       `json:"stayUrl"`
	FolioURL      string       `json:"folioUrl"`
	StatusURL     string       `json:"statusUrl"`
}

type DailyOperationsData struct {
	Tab             string             `json:"tab"`
	Date            string             `json:"date"`
	BusinessDate    string             `json:"businessDate"`
	Currency        string             `json:"currency"`
	ArrivalsCount   int                `json:"arrivalsCount"`
	DeparturesCount int                `json:"departuresCount"`
	InHouseCount    int                `json:"inHouseCount"`
	Rows            []OperationStayRow `json:"rows"`
}

func BuildDailyOperations(ctx context.Context, prop *models.Property, tab string, target date.Date) (DailyOperationsData, error) {
	if tab != "departures" && tab != "in_house" {
		tab = "arrivals"
	}

	arrCount, depCount, inCount, err := loadOperationCounts(ctx, prop.ID, target, target == prop.BusinessDate)
	if err != nil {
		return DailyOperationsData{}, err
	}
	rows, err := loadOperationRows(ctx, prop, tab, target, target == prop.BusinessDate)
	if err != nil {
		return DailyOperationsData{}, err
	}

	return DailyOperationsData{
		Tab: tab, Date: target.String(), BusinessDate: prop.BusinessDate.String(), Currency: prop.Currency,
		ArrivalsCount: arrCount, DeparturesCount: depCount, InHouseCount: inCount, Rows: rows,
	}, nil
}

func loadOperationCounts(ctx context.Context, propertyID int64, target date.Date, includeOverdue bool) (int, int, int, error) {
	arrClause := "arrival_date = ?"
	depClause := "departure_date = ?"
	if includeOverdue {
		arrClause = "((status = 'confirmed' and arrival_date <= ?) or (status = 'checked_in' and arrival_date = ?))"
		depClause = "((status = 'checked_in' and departure_date <= ?) or (status = 'checked_out' and departure_date = ?))"
	}

	var arrCount, depCount int
	var err error
	if includeOverdue {
		arrCount, err = db.SelectOne[int](ctx, "select count(*)::int from stays where property_id = ? and "+arrClause, propertyID, target, target)
		if err != nil {
			return 0, 0, 0, err
		}
		depCount, err = db.SelectOne[int](ctx, "select count(*)::int from stays where property_id = ? and "+depClause, propertyID, target, target)
		if err != nil {
			return 0, 0, 0, err
		}
	} else {
		arrCount, err = db.SelectOne[int](ctx, "select count(*)::int from stays where property_id = ? and status in ('confirmed', 'checked_in') and "+arrClause, propertyID, target)
		if err != nil {
			return 0, 0, 0, err
		}
		depCount, err = db.SelectOne[int](ctx, "select count(*)::int from stays where property_id = ? and status in ('checked_in', 'checked_out') and "+depClause, propertyID, target)
		if err != nil {
			return 0, 0, 0, err
		}
	}

	inCount, err := db.SelectOne[int](ctx, `
		select count(*)::int from stays
		where property_id = ? and status = 'checked_in'
		  and arrival_date <= ? and departure_date > ?
	`, propertyID, target, target)
	return arrCount, depCount, inCount, err
}

type operationDBRow struct {
	ID            int64                     `db:"id"`
	Reference     string                    `db:"reference"`
	GuestName     string                    `db:"guest_name"`
	GuestPhone    *string                   `db:"guest_phone"`
	UnitName      string                    `db:"unit_name"`
	UnitTypeName  string                    `db:"unit_type_name"`
	UnitCleaning  models.HousekeepingStatus `db:"housekeeping_status"`
	ArrivalDate   date.Date                 `db:"arrival_date"`
	DepartureDate date.Date                 `db:"departure_date"`
	Adults        int                       `db:"adults"`
	Children      int                       `db:"children"`
	Status        models.StayStatus         `db:"status"`
	FolioBalance  numeric.Decimal           `db:"folio_balance"`
}

func loadOperationRows(ctx context.Context, prop *models.Property, tab string, target date.Date, includeOverdue bool) ([]OperationStayRow, error) {
	rows, err := queryOperationRows(ctx, prop.ID, tab, target, includeOverdue)
	if err != nil {
		return nil, err
	}

	out := make([]OperationStayRow, len(rows))
	for i, r := range rows {
		overdue := (tab == "arrivals" && r.Status == models.StayConfirmed && r.ArrivalDate.Before(target)) ||
			(tab == "departures" && r.Status == models.StayCheckedIn && r.DepartureDate.Before(target))
		out[i] = OperationStayRow{
			ID: r.ID, Reference: r.Reference, GuestName: r.GuestName, GuestPhone: r.GuestPhone,
			UnitName: r.UnitName, UnitTypeName: r.UnitTypeName, UnitCleaning: r.UnitCleaning.Label(),
			ArrivalDate: r.ArrivalDate.String(), DepartureDate: r.DepartureDate.String(),
			Nights: r.ArrivalDate.DaysUntil(r.DepartureDate), Adults: r.Adults, Children: r.Children,
			Status: r.Status.Badge(), FolioBalance: r.FolioBalance.Round(2).String(), Overdue: overdue,
			CanCheckIn:  r.Status == models.StayConfirmed,
			CanCheckOut: r.Status == models.StayCheckedIn,
			StayURL:     fmt.Sprintf("/p/%s/stays/%d", prop.Code, r.ID),
			FolioURL:    fmt.Sprintf("/p/%s/stays/%d/folio", prop.Code, r.ID),
			StatusURL:   fmt.Sprintf("/p/%s/stays/%d/status", prop.Code, r.ID),
		}
	}
	return out, nil
}

func queryOperationRows(ctx context.Context, propertyID int64, tab string, target date.Date, includeOverdue bool) ([]operationDBRow, error) {
	const baseSelect = `
		select s.id, s.reference, g.name as guest_name, g.phone as guest_phone,
		       coalesce(u.name, 'Unassigned') as unit_name, ut.name as unit_type_name,
		       coalesce(u.housekeeping_status, 'clean') as housekeeping_status,
		       s.arrival_date, s.departure_date, s.adults, s.children, s.status,
		       coalesce((
		           select sum(fl.amount) from folios f join folio_lines fl on fl.folio_id = f.id
		           where f.stay_id = s.id and f.status <> 'voided'
		       ), 0) as folio_balance
		from stays s
		join guests g on g.id = s.guest_id
		left join units u on u.id = s.unit_id
		join unit_types ut on ut.id = s.unit_type_id
		where s.property_id = ?
	`
	switch tab {
	case "departures":
		if includeOverdue {
			return db.Select[operationDBRow](ctx, baseSelect+`
				and ((s.status = 'checked_in' and s.departure_date <= ?) or (s.status = 'checked_out' and s.departure_date = ?))
				order by s.departure_date asc, s.id asc`, propertyID, target, target)
		}
		return db.Select[operationDBRow](ctx, baseSelect+`
			and s.status in ('checked_in', 'checked_out') and s.departure_date = ?
			order by s.id asc`, propertyID, target)
	case "in_house":
		return db.Select[operationDBRow](ctx, baseSelect+`
			and s.status = 'checked_in' and s.arrival_date <= ? and s.departure_date > ?
			order by s.departure_date asc, s.id asc`, propertyID, target, target)
	default:
		if includeOverdue {
			return db.Select[operationDBRow](ctx, baseSelect+`
				and ((s.status = 'confirmed' and s.arrival_date <= ?) or (s.status = 'checked_in' and s.arrival_date = ?))
				order by s.arrival_date asc, s.id asc`, propertyID, target, target)
		}
		return db.Select[operationDBRow](ctx, baseSelect+`
			and s.status in ('confirmed', 'checked_in') and s.arrival_date = ?
			order by s.id asc`, propertyID, target)
	}
}
