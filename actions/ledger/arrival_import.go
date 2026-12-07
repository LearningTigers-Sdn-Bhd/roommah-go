package ledger

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/integrations/arrivalfile"
	"app/models"
)

var (
	ErrArrivalImportReason = errors.New("Enter the reason for importing these arrivals.")
	ErrArrivalImportEmpty  = errors.New("The file has no new arrivals to import.")
)

type ArrivalImportError struct {
	Row     int
	Problem string
}

func (e *ArrivalImportError) Error() string { return fmt.Sprintf("Row %d: %s", e.Row, e.Problem) }

type ArrivalImportResult struct{ Bookings, Units int }

func ImportArrivals(ctx context.Context, prop *models.Property, actor *models.User, filename, reason string, override bool, raw []arrivalfile.Row) (ArrivalImportResult, error) {
	reason = strings.TrimSpace(reason)
	if reason == "" || len(reason) > 500 {
		return ArrivalImportResult{}, ErrArrivalImportReason
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (ArrivalImportResult, error) {
		locked, err := db.SelectOne[models.Property](ctx, "select * from properties where id = ? for update", prop.ID)
		if err != nil {
			return ArrivalImportResult{}, err
		}
		plan, err := PlanArrivalImport(ctx, &locked, raw)
		if err != nil {
			return ArrivalImportResult{}, err
		}
		grouped, err := groupArrivalImportRows(plan.Rows)
		if err != nil {
			return ArrivalImportResult{}, err
		}
		if err := lockArrivalImportTypes(ctx, prop.ID, grouped); err != nil {
			return ArrivalImportResult{}, err
		}
		result := ArrivalImportResult{Bookings: len(grouped)}
		for _, rows := range grouped {
			if err := importArrivalGroup(ctx, &locked, actor, rows, reason, override); err != nil {
				return ArrivalImportResult{}, err
			}
			result.Units += len(rows)
		}
		err = core.LogActivity(ctx, &prop.ID, actor, "reservation.arrivals_imported", "property", prop.ID, map[string]any{
			"file": filename, "reason": reason, "bookings": result.Bookings, "units": result.Units,
		})
		return result, err
	})
}

func groupArrivalImportRows(rows []ArrivalImportRow) ([][]ArrivalImportRow, error) {
	var result [][]ArrivalImportRow
	groups := make(map[string]int)
	for _, row := range rows {
		if len(row.Problems) != 0 {
			return nil, &ArrivalImportError{Row: row.Number, Problem: strings.Join(row.Problems, " ")}
		}
		if row.Outcome == models.ArrivalImportAlready || row.Outcome == models.ArrivalImportSkipped {
			continue
		}
		key := strings.ToLower(row.Group) + ":" + string(row.Outcome)
		index, exists := groups[key]
		if !exists {
			index = len(result)
			groups[key] = index
			result = append(result, nil)
		}
		result[index] = append(result[index], row)
	}
	if len(result) == 0 {
		return nil, ErrArrivalImportEmpty
	}
	return result, nil
}

func lockArrivalImportTypes(ctx context.Context, propertyID int64, groups [][]ArrivalImportRow) error {
	var units []CreateStayInput
	for _, group := range groups {
		for _, row := range group {
			units = append(units, CreateStayInput{UnitTypeID: row.unitTypeID})
		}
	}
	return lockGroupUnitTypes(ctx, propertyID, units)
}

func importArrivalGroup(ctx context.Context, prop *models.Property, actor *models.User, rows []ArrivalImportRow, reason string, override bool) error {
	first := rows[0]
	booker, err := importArrivalGuest(ctx, prop.ID, first.Guest)
	if err != nil {
		return err
	}
	group, err := insertStayGroup(ctx, prop, CreateStayGroupInput{
		BookerID: booker.ID, Name: core.TrimOptional(&first.Company), BillingMode: models.BillingMasterPays,
		BookingSourceID: first.sourceID, CompanyID: first.companyID, ExternalReference: &first.Group,
	})
	if err != nil {
		return err
	}
	for _, row := range rows {
		if err := importArrivalStay(ctx, prop, actor, group, row, reason, override); err != nil {
			return err
		}
	}
	if err := syncGroupRouting(ctx, prop, group); err != nil {
		return err
	}
	if group.CompanyID != nil && first.Outcome == models.ArrivalImportBooking {
		return setReservationPaymentSchedule(ctx, prop, &group)
	}
	return nil
}

func importArrivalGuest(ctx context.Context, propertyID int64, name string) (models.Guest, error) {
	key := NormalizeNameKey(name)
	saved, err := model.Query[models.Guest]().WhereEq("property_id", propertyID).WhereEq("name_key", key).
		WhereNull("anonymized_at").WhereNull("merged_into_id").OrderBy("id").First(ctx)
	if db.IsNotFound(err) {
		return FindOrCreateGuest(ctx, propertyID, name, nil, nil, nil)
	}
	return saved, err
}
