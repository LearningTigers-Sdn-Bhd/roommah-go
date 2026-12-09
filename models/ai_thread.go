package models

type AIThread struct {
	ID         string  `json:"id" db:",uuid"`
	PropertyID int64   `json:"property_id"`
	Place      AIPlace `json:"place"`
	Language   *string `json:"language"`
}

func (AIThread) TableName() string {
	return "ai_threads"
}
