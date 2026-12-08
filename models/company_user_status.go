package models

type CompanyUserStatus string

const (
	CompanyUserPending CompanyUserStatus = "pending"
	CompanyUserActive  CompanyUserStatus = "active"
	CompanyUserRevoked CompanyUserStatus = "revoked"
)

func (s CompanyUserStatus) Label() string {
	switch s {
	case CompanyUserPending:
		return "Pending"
	case CompanyUserActive:
		return "Active"
	case CompanyUserRevoked:
		return "Revoked"
	default:
		return ""
	}
}

func (s CompanyUserStatus) CanTransitionTo(next CompanyUserStatus) bool {
	return s == CompanyUserPending && next == CompanyUserActive ||
		(s == CompanyUserPending || s == CompanyUserActive) && next == CompanyUserRevoked
}
