package models

type AIConnection struct {
	ID         int64 `json:"id"`
	PropertyID int64 `json:"property_id"`
	APITokenID int64 `json:"api_token_id" db:"api_token_id"`
}

func (AIConnection) TableName() string {
	return "ai_connections"
}
