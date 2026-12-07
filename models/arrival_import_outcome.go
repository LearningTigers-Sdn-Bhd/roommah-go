package models

type ArrivalImportOutcome string

const (
	ArrivalImportBooking       ArrivalImportOutcome = "booking"
	ArrivalImportPastInHouse   ArrivalImportOutcome = "past_in_house"
	ArrivalImportPastCompleted ArrivalImportOutcome = "past_checked_out"
	ArrivalImportSkipped       ArrivalImportOutcome = "skipped"
	ArrivalImportAlready       ArrivalImportOutcome = "already_imported"
)

func (o ArrivalImportOutcome) IsPast() bool {
	return o == ArrivalImportPastInHouse || o == ArrivalImportPastCompleted
}
