package models

import "time"

type Permission string

const (
	PermSettingsManage     Permission = "settings.manage"
	PermStaffView          Permission = "staff.view"
	PermStaffManage        Permission = "staff.manage"
	PermRolesManage        Permission = "roles.manage"
	PermUnitsView          Permission = "units.view"
	PermUnitsManage        Permission = "units.manage"
	PermRatesView          Permission = "rates.view"
	PermRatesManage        Permission = "rates.manage"
	PermReservationsView   Permission = "reservations.view"
	PermReservationsManage Permission = "reservations.manage"
	PermFolioPostCharge    Permission = "folio.post-charge"
	PermFolioReverse       Permission = "folio.reverse"
	PermFolioClose         Permission = "folio.close"
	PermFolioReopen        Permission = "folio.reopen"
	PermPaymentRecord      Permission = "payment.record"
	PermPaymentRefund      Permission = "payment.refund"
	PermNightAuditRun      Permission = "night-audit.run"
)

func AllPermissions() []Permission {
	return []Permission{
		PermSettingsManage, PermStaffView, PermStaffManage, PermRolesManage,
		PermUnitsView, PermUnitsManage, PermRatesView, PermRatesManage,
		PermReservationsView, PermReservationsManage,
		PermFolioPostCharge, PermFolioReverse, PermFolioClose, PermFolioReopen,
		PermPaymentRecord, PermPaymentRefund, PermNightAuditRun,
	}
}

func IsValidPermission(p Permission) bool {
	for _, valid := range AllPermissions() {
		if valid == p {
			return true
		}
	}
	return false
}

type DefaultRole string

const (
	RoleOwner      DefaultRole = "owner"
	RoleManager    DefaultRole = "manager"
	RoleOperations DefaultRole = "operations"
	RoleCleaning   DefaultRole = "cleaning"
	RoleFinance    DefaultRole = "finance"
)

func AllDefaultRoles() []DefaultRole {
	return []DefaultRole{RoleOwner, RoleManager, RoleOperations, RoleCleaning, RoleFinance}
}

func (r DefaultRole) Label() string {
	switch r {
	case RoleOwner:
		return "Owner"
	case RoleManager:
		return "Manager"
	case RoleOperations:
		return "Operations"
	case RoleCleaning:
		return "Cleaning"
	case RoleFinance:
		return "Finance"
	default:
		return string(r)
	}
}

func (r DefaultRole) DefaultPermissions() []Permission {
	switch r {
	case RoleOwner:
		return AllPermissions()
	case RoleManager:
		return []Permission{
			PermSettingsManage, PermStaffView, PermStaffManage,
			PermUnitsView, PermUnitsManage, PermRatesView, PermRatesManage,
			PermReservationsView, PermReservationsManage,
			PermFolioPostCharge, PermFolioReverse, PermFolioClose, PermFolioReopen,
			PermPaymentRecord, PermPaymentRefund, PermNightAuditRun,
		}
	case RoleOperations:
		return []Permission{
			PermUnitsView, PermRatesView, PermReservationsView, PermReservationsManage,
			PermFolioPostCharge, PermFolioClose, PermPaymentRecord, PermPaymentRefund,
			PermNightAuditRun,
		}
	case RoleCleaning:
		return []Permission{PermUnitsView}
	case RoleFinance:
		return []Permission{
			PermReservationsView, PermFolioPostCharge, PermFolioReverse,
			PermFolioClose, PermFolioReopen, PermPaymentRecord, PermPaymentRefund,
		}
	default:
		return nil
	}
}

type Role struct {
	ID          int64        `json:"id"`
	PropertyID  int64        `json:"property_id"`
	Name        string       `json:"name"`
	DefaultRole *DefaultRole `json:"default_role"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

func (r Role) IsOwner() bool {
	return r.DefaultRole != nil && *r.DefaultRole == RoleOwner
}
