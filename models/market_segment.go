package models

import "time"

type MarketSegment struct {
	ID         int64      `json:"id"`
	PropertyID int64      `json:"-"`
	Name       string     `json:"name"`
	Active     bool       `json:"active"`
	ArchivedAt *time.Time `json:"-"`
	CreatedAt  time.Time  `json:"-"`
	UpdatedAt  time.Time  `json:"-"`
	Property   *Property  `json:"-" model:"belongs_to"`
}
