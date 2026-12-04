package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/mail"
)

type User struct {
	ID                 int64      `json:"id"`
	PropertyID         *int64     `json:"property_id"`
	LastPropertyID     *int64     `json:"last_property_id"`
	IsAdmin            bool       `json:"is_admin" db:",default"`
	Name               string     `json:"name"`
	Email              string     `json:"email"`
	EmailVerifiedAt    *time.Time `json:"email_verified_at"`
	Password           string     `json:"-"`
	RememberToken      *string    `json:"-"`
	MustChangePassword bool       `json:"must_change_password" db:",default"`
	DeactivatedAt      *time.Time `json:"deactivated_at"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`

	Property *Property `json:"property,omitzero" model:"belongs_to"`
}

func (u User) IsActive() bool {
	return u.DeactivatedAt == nil
}

func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
