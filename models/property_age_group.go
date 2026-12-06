package models

type PropertyAgeGroup struct {
	ID         int64  `json:"id"`
	PropertyID int64  `json:"-"`
	Label      string `json:"label"`
	MinAge     int    `json:"min_age"`
	MaxAge     int    `json:"max_age"`
	Active     bool   `json:"-" db:",default"`
}
