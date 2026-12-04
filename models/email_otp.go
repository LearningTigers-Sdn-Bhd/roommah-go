package models

import "time"

type EmailOTP struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	CodeHash  string    `json:"-"`
	Attempts  int16     `json:"attempts" db:",default"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

func (EmailOTP) TableName() string {
	return "email_otps"
}
