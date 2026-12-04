package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/feature"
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

func (p *Property) FeatureScope() string {
	if p == nil {
		return ""
	}
	return feature.KeyOf("property", p.ID)
}

func AccessProperty(property *Property) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if user != nil && user.IsActive() && user.PropertyID != nil && *user.PropertyID == property.ID {
			return nil
		}

		return auth.DenyAsNotFound()
	}
}
