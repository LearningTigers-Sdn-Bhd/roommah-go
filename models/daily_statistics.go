package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

type DailyStatistic struct {
	DayUseSold       int             `json:"day_use_sold"`
	DayUseRevenue    numeric.Decimal `json:"day_use_revenue"`
	ID               int64           `json:"id"`
	PropertyID       int64           `json:"property_id"`
	BusinessDate     date.Date       `json:"business_date"`
	UnitsAvailable   int             `json:"units_available"`
	UnitsOccupied    *int            `json:"units_occupied"`
	UnitsBlockedFree *int            `json:"units_blocked_free"`
	UnitsSold        int             `json:"units_sold"`
	Occupancy        numeric.Decimal `json:"occupancy"`
	ADR              numeric.Decimal `json:"adr" db:"adr"`
	RevPAR           numeric.Decimal `json:"revpar" db:"revpar"`
	RoomRevenue      numeric.Decimal `json:"room_revenue"`
	Arrivals         int             `json:"arrivals"`
	Departures       int             `json:"departures"`
	NoShows          int             `json:"no_shows"`
	InHouseGuests    int             `json:"in_house_guests"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`
}

func (DailyStatistic) TableName() string {
	return "daily_statistics"
}

type DailyRevenue struct {
	ID                int64           `json:"id"`
	PropertyID        int64           `json:"property_id"`
	BusinessDate      date.Date       `json:"business_date"`
	CodeKey           string          `json:"code_key"`
	TransactionCodeID *int64          `json:"transaction_code_id"`
	Amount            numeric.Decimal `json:"amount"`
	LineCount         int             `json:"line_count"`
	CreatedAt         time.Time       `json:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at"`
}

func (DailyRevenue) TableName() string {
	return "daily_revenue"
}
