package models

import (
	"time"

	"go.laravel.com/date"
)

type Property struct {
	ID           int64     `json:"id"`
	Code         string    `json:"code"`
	Name         string    `json:"name"`
	Currency     string    `json:"currency" db:",default"`
	BusinessDate date.Date `json:"business_date"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
