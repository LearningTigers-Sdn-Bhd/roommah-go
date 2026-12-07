package ledger

import (
	"strings"

	"go.laravel.com/numeric"

	"app/integrations/arrivalfile"
	"app/models"
)

func planArrivalRow(source arrivalfile.Row, plan ArrivalImportPlan) ArrivalImportRow {
	row := ArrivalImportRow{
		Number: source.Number, Reference: source.Reference, Group: source.GroupReference(), Guest: source.Guest,
		Unit: source.Unit, UnitType: source.UnitType, Company: source.Company, Source: source.Source,
		Notes: source.Notes, Outcome: models.ArrivalImportBooking, Problems: []string{},
	}
	status := strings.ToLower(strings.ReplaceAll(source.Status, "_", " "))
	switch status {
	case "released", "cancelled", "void", "no show", "no-show":
		row.Outcome = models.ArrivalImportSkipped
		return row
	case "hold", "hold confirm booking":
		row.Notes = strings.TrimSpace("Hold in old system\n" + row.Notes)
	case "", "confirmed", "confirm booking", "in house", "checked in", "checked out":
	default:
		row.Problems = append(row.Problems, "Unknown reservation status.")
	}
	row.Arrival, row.ArrivalTime = parseArrivalDate(source.Arrival)
	row.Departure, row.DepartureTime = parseArrivalDate(source.Departure)
	validateArrivalDates(&row, plan, status)
	validateArrivalAmounts(&row, plan, source)
	return row
}

func validateArrivalDates(row *ArrivalImportRow, plan ArrivalImportPlan, status string) {
	if row.Group == "" || row.Guest == "" || len(row.Reference) > 100 || len(row.Guest) > 200 {
		row.Problems = append(row.Problems, "Enter a reservation reference and guest name.")
	}
	if row.Arrival.IsZero() || !row.Departure.After(row.Arrival) || row.Arrival.DaysUntil(row.Departure) > 366 {
		row.Problems = append(row.Problems, "Enter valid arrival and departure dates.")
		return
	}
	if row.Arrival.Before(plan.GoLive) {
		row.Problems = append(row.Problems, "Arrival is before the property's first business date.")
	}
	if row.Arrival.Before(plan.BusinessDate) {
		row.Outcome = models.ArrivalImportPastInHouse
		if !row.Departure.After(plan.BusinessDate) {
			row.Outcome = models.ArrivalImportPastCompleted
		}
	}
	if (status == "checked in" || status == "in house") && (row.Arrival.After(plan.BusinessDate) || !row.Departure.After(plan.BusinessDate)) {
		row.Problems = append(row.Problems, "The imported in-house dates do not cover the business date.")
	}
	if status == "checked out" && row.Departure.After(plan.BusinessDate) {
		row.Problems = append(row.Problems, "The imported checkout is after the business date.")
	}
}

func validateArrivalAmounts(row *ArrivalImportRow, plan ArrivalImportPlan, source arrivalfile.Row) {
	var err error
	row.Adults, err = arrivalfile.GuestCount(source.Adults, 0)
	if err != nil || row.Adults < 1 || row.Adults > 999 {
		row.Problems = append(row.Problems, "Enter at least one adult.")
	}
	row.Children, err = arrivalfile.GuestCount(source.Children, 0)
	if err != nil || row.Children < 0 || row.Children > 50 {
		row.Problems = append(row.Problems, "Enter between 0 and 50 children.")
	}
	row.Total, err = numeric.Parse(strings.ReplaceAll(source.Total, ",", ""))
	if source.Nights != "" {
		rate, rateErr := numeric.Parse(strings.ReplaceAll(source.Rate, ",", ""))
		nights, nightErr := arrivalfile.GuestCount(source.Nights, 0)
		row.Total, err = rate.Mul(numeric.FromInt(int64(nights))), rateErr
		if nightErr != nil || nights < 1 {
			row.Problems = append(row.Problems, "Enter the number of nights.")
		}
	}
	if err != nil || !validArrivalMoney(row.Total) {
		row.Problems = append(row.Problems, "Enter the non-negative stay total with up to two decimals.")
	}
	if source.Deposit != "" {
		row.Deposit, err = numeric.Parse(strings.ReplaceAll(source.Deposit, ",", ""))
		if err != nil || !validArrivalMoney(row.Deposit) {
			row.Problems = append(row.Problems, "Enter a non-negative deposit with up to two decimals.")
		} else if row.Deposit.Sign() > 0 && !plan.BusinessDate.Before(plan.MigrationUntil) {
			row.Problems = append(row.Problems, "The migration window for deposits is closed.")
		}
	}
	row.Deposit, row.Total = row.Deposit.Round(2), row.Total.Round(2)
}

func validArrivalMoney(amount numeric.Decimal) bool {
	return amount.Sign() >= 0 && amount.Equal(amount.Round(2)) && amount.Cmp(numeric.FromInt(10000000000)) < 0
}
