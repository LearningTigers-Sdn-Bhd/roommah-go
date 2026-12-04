package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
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

func AccessProperty(property *Property) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if user != nil && user.PropertyID != nil && *user.PropertyID == property.ID {
			return nil
		}

		return auth.DenyAsNotFound()
	}
}
