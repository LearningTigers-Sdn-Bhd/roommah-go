package models

import "time"

type AIConnection struct {
	ID          int64      `json:"id"`
	PropertyID  int64      `json:"property_id"`
	Name        string     `json:"name"`
	TokenDigest *string    `json:"-" db:"token_digest"`
	LastUsedAt  *time.Time `json:"last_used_at"`
	RevokedAt   *time.Time `json:"revoked_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

func (AIConnection) TableName() string {
	return "ai_connections"
}

func (c AIConnection) IsActive() bool {
	return c.RevokedAt == nil && c.TokenDigest != nil && *c.TokenDigest != ""
}

func (c AIConnection) StatusBadge() Badge {
	if c.RevokedAt != nil {
		return Badge{Value: "revoked", Label: "Revoked", Tone: ToneNeutral}
	}
	return Badge{Value: "active", Label: "Active", Tone: ToneSuccess}
}
