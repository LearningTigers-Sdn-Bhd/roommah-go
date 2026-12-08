package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/mail"
)

type User struct {
	ID                         int64      `json:"id"`
	PartnerID                  *int64     `json:"partner_id"`
	PropertyID                 *int64     `json:"property_id"`
	LastPropertyID             *int64     `json:"last_property_id"`
	IsAdmin                    bool       `json:"is_admin" db:",default"`
	IsCompanyUser              bool       `json:"is_company_user" db:",default"`
	IsUnitOwner                bool       `json:"is_unit_owner" db:",default"`
	Name                       string     `json:"name"`
	Email                      string     `json:"email"`
	EmailVerifiedAt            *time.Time `json:"email_verified_at"`
	Password                   string     `json:"-"`
	TwoFactorSecret            *string    `json:"-"`
	TwoFactorRecoveryCodes     *string    `json:"-"`
	TwoFactorConfirmedAt       *time.Time `json:"two_factor_confirmed_at"`
	TwoFactorLastUsedStep      *int64     `json:"-"`
	EmailDeviceCheck           bool       `json:"email_device_check" db:",default"`
	RememberToken              *string    `json:"-"`
	MustChangePassword         bool       `json:"must_change_password" db:",default"`
	TemporaryPasswordExpiresAt *time.Time `json:"-"`
	DeactivatedAt              *time.Time `json:"deactivated_at"`
	CreatedAt                  time.Time  `json:"created_at"`
	UpdatedAt                  time.Time  `json:"updated_at"`

	Property *Property `json:"property,omitzero" model:"belongs_to"`
}

func (u User) IsActive() bool {
	return u.DeactivatedAt == nil
}

func (u User) HasConfirmedTwoFactor() bool {
	return u.TwoFactorSecret != nil && u.TwoFactorConfirmedAt != nil
}

func (u User) HasPendingTwoFactor() bool {
	return u.TwoFactorSecret != nil && u.TwoFactorConfirmedAt == nil
}

func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
