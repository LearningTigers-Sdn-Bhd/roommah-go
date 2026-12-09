package models

import (
	"strings"
	"time"
)

type APIToken struct {
	ID          int64      `json:"id"`
	PropertyID  int64      `json:"-"`
	Name        string     `json:"name"`
	Ability     APIAbility `json:"ability"`
	TokenDigest string     `json:"-"`
	ExpiresAt   *time.Time `json:"expires_at"`
	RevokedAt   *time.Time `json:"revoked_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"-"`
	Property    *Property  `json:"-" model:"belongs_to"`
}

type APIAbility string

const (
	APIAbilityAIChat  APIAbility = "ai:chat"
	APIAbilityKiosk   APIAbility = "kiosk:*"
	APIAbilityKeyport APIAbility = "keyport:agent"
)

func APIAbilityOptions() []EnumOption {
	return []EnumOption{
		{Value: string(APIAbilityKiosk), Label: "Kiosk"},
	}
}

func (a APIAbility) Allows(required APIAbility) bool {
	switch a {
	case APIAbilityAIChat:
		return required == APIAbilityAIChat
	case APIAbilityKiosk:
		return strings.HasPrefix(string(required), "kiosk:") && required != "kiosk:"
	case APIAbilityKeyport:
		return required == APIAbilityKeyport
	default:
		return false
	}
}
