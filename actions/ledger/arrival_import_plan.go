package ledger

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/integrations/arrivalfile"
	"app/models"
)

type ArrivalImportRow struct {
	Number        int                         `json:"number"`
	Reference     string                      `json:"reference"`
	Group         string                      `json:"group"`
	Guest         string                      `json:"guest"`
	Unit          string                      `json:"unit"`
	UnitType      string                      `json:"unit_type"`
	Company       string                      `json:"company"`
	Source        string                      `json:"source"`
	Arrival       date.Date                   `json:"arrival"`
	Departure     date.Date                   `json:"departure"`
	ArrivalTime   string                      `json:"arrival_time"`
	DepartureTime string                      `json:"departure_time"`
	Adults        int                         `json:"adults"`
	Children      int                         `json:"children"`
	Total         numeric.Decimal             `json:"total"`
	Deposit       numeric.Decimal             `json:"deposit"`
	Outcome       models.ArrivalImportOutcome `json:"outcome"`
	Problems      []string                    `json:"problems"`
	Notes         string                      `json:"-"`
	unitID        *int64
	unitTypeID    int64
	companyID     *int64
	sourceID      *int64
}

type ArrivalImportPlan struct {
	Rows           []ArrivalImportRow `json:"rows"`
	GoLive         date.Date          `json:"go_live"`
	MigrationUntil date.Date          `json:"migration_until"`
	BusinessDate   date.Date          `json:"business_date"`
}

type arrivalImportOptions struct {
	units     []models.Unit
	types     []models.UnitType
	companies []BookingCompanyOption
	sources   []models.BookingSource
	imported  map[string]bool
}

func PlanArrivalImport(ctx context.Context, prop *models.Property, raw []arrivalfile.Row) (ArrivalImportPlan, error) {
	plan, err := arrivalImportDates(ctx, prop)
	if err != nil {
		return plan, err
	}
	options, err := loadArrivalImportOptions(ctx, prop.ID)
	if err != nil {
		return plan, err
	}
	seen := make(map[string]bool, len(raw))
	for _, source := range raw {
		row := planArrivalRow(source, plan)
		if row.Outcome == models.ArrivalImportSkipped {
			plan.Rows = append(plan.Rows, row)
			continue
		}
		if options.imported[strings.ToLower(row.Group)] {
			row.Outcome, row.Problems = models.ArrivalImportAlready, []string{}
		} else {
			if seen[strings.ToLower(row.Reference)] {
				row.Problems = append(row.Problems, "Duplicate reservation reference.")
			}
			matchArrivalRow(&row, options)
			seen[strings.ToLower(row.Reference)] = true
		}
		plan.Rows = append(plan.Rows, row)
	}
	return plan, nil
}

func arrivalImportDates(ctx context.Context, prop *models.Property) (ArrivalImportPlan, error) {
	plan := ArrivalImportPlan{BusinessDate: prop.BusinessDate, Rows: []ArrivalImportRow{}}
	var err error
	plan.GoLive, err = db.SelectOne[date.Date](ctx, "select coalesce(min(date), ?::date) from business_dates where property_id = ?", prop.BusinessDate, prop.ID)
	if err != nil {
		return plan, err
	}
	days, err := db.SelectOne[int](ctx, "select coalesce((select migration_window_days from property_settings where property_id = ?), 60)", prop.ID)
	plan.MigrationUntil = plan.GoLive.AddDays(days)
	return plan, err
}

func loadArrivalImportOptions(ctx context.Context, propertyID int64) (arrivalImportOptions, error) {
	var options arrivalImportOptions
	var err error
	options.units, err = model.Query[models.Unit]().WhereEq("property_id", propertyID).WhereNull("archived_at").Get(ctx)
	if err != nil {
		return options, err
	}
	options.types, err = model.Query[models.UnitType]().WhereEq("property_id", propertyID).WhereNull("archived_at").Get(ctx)
	if err != nil {
		return options, err
	}
	options.companies, err = BookingCompanyOptions(ctx, propertyID)
	if err != nil {
		return options, err
	}
	options.sources, err = model.Query[models.BookingSource]().WhereEq("property_id", propertyID).WhereEq("is_active", true).WhereNull("deleted_at").Get(ctx)
	if err != nil {
		return options, err
	}
	references, err := db.Select[string](ctx, `select lower(external_reference) from stay_groups where property_id = ? and external_reference is not null
		union select lower(external_reference) from stays where property_id = ? and external_reference is not null`, propertyID, propertyID)
	options.imported = make(map[string]bool, len(references))
	for _, reference := range references {
		options.imported[reference] = true
	}
	return options, err
}

func matchArrivalRow(row *ArrivalImportRow, options arrivalImportOptions) {
	typeIndex := slices.IndexFunc(options.types, func(unitType models.UnitType) bool {
		return arrivalTypeKey(unitType.Name) == arrivalTypeKey(row.UnitType)
	})
	if row.Unit != "" {
		unitIndex := slices.IndexFunc(options.units, func(unit models.Unit) bool { return strings.EqualFold(unit.Name, row.Unit) })
		if unitIndex < 0 {
			row.Problems = append(row.Problems, fmt.Sprintf("Unknown unit %s.", row.Unit))
		} else {
			unit := options.units[unitIndex]
			row.unitID, row.unitTypeID = &unit.ID, unit.UnitTypeID
			if typeIndex >= 0 && row.unitTypeID != options.types[typeIndex].ID {
				row.Problems = append(row.Problems, "The unit belongs to another unit type.")
			}
		}
	} else if typeIndex >= 0 {
		row.unitTypeID = options.types[typeIndex].ID
	} else {
		row.Problems = append(row.Problems, "Select a known unit or unit type.")
	}
	if row.Outcome.IsPast() && row.unitID == nil {
		row.Problems = append(row.Problems, "A past stay needs an assigned unit.")
	}
	matchArrivalCompanyAndSource(row, options)
}

func matchArrivalCompanyAndSource(row *ArrivalImportRow, options arrivalImportOptions) {
	if row.Company != "" {
		i := slices.IndexFunc(options.companies, func(company BookingCompanyOption) bool { return strings.EqualFold(company.Name, row.Company) })
		if i < 0 {
			row.Problems = append(row.Problems, "Unknown company.")
		} else {
			row.companyID = new(options.companies[i].ID)
		}
	}
	if row.Source == "" {
		row.Source = "Phone"
		i := slices.IndexFunc(options.sources, func(source models.BookingSource) bool { return strings.EqualFold(source.Name, "Phone") })
		if i >= 0 {
			row.sourceID = new(options.sources[i].ID)
		}
		return
	}
	i := slices.IndexFunc(options.sources, func(source models.BookingSource) bool { return strings.EqualFold(source.Name, row.Source) })
	if i < 0 || !options.sources[i].Type.StaffCanCreate() {
		row.Problems = append(row.Problems, "Choose an active staff booking source.")
		return
	}
	row.sourceID = new(options.sources[i].ID)
}

func arrivalTypeKey(name string) string {
	words := strings.FieldsFunc(strings.ToLower(name), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	words = slices.DeleteFunc(words, func(word string) bool { return word == "room" })
	slices.Sort(words)
	return strings.Join(words, " ")
}

func parseArrivalDate(raw string) (date.Date, string) {
	for _, layout := range []string{"2006-01-02", "02/01/2006", "2/1/2006", "2/1/2006 3:04:05 PM", "2006-01-02 15:04:05", "2/1/2006 15:04"} {
		if value, err := time.Parse(layout, raw); err == nil {
			clock := ""
			if len(raw) > 10 {
				clock = value.Format("15:04")
			}
			return date.Of(value), clock
		}
	}
	return date.Date{}, ""
}
