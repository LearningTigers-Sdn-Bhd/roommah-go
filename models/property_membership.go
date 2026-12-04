package models

import "time"

type PropertyMembership struct {
	ID            int64      `json:"id"`
	PropertyID    int64      `json:"property_id"`
	UserID        int64      `json:"user_id"`
	RoleID        int64      `json:"role_id"`
	DeactivatedAt *time.Time `json:"deactivated_at"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`

	Property *Property `json:"property,omitzero" model:"belongs_to"`
	User     *User     `json:"user,omitzero" model:"belongs_to"`
	Role     *Role     `json:"role,omitzero" model:"belongs_to"`
}

func (m PropertyMembership) IsActive() bool {
	return m.DeactivatedAt == nil
}
