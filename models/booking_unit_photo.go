package models

type BookingUnitPhoto struct {
	ID         int64  `json:"id"`
	UnitTypeID int64  `json:"unit_type_id"`
	AltText    string `json:"alt_text"`
	Position   int    `json:"position"`
	Active     bool   `json:"active"`
	URL        string `json:"url"`
}
