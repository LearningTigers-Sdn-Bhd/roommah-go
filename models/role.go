package models

import "time"

type Permission string

const (
	PermOnboardingManage          Permission = "onboarding.manage"
	PermSettingsManage            Permission = "settings.manage"
	PermStaffView                 Permission = "staff.view"
	PermStaffManage               Permission = "staff.manage"
	PermRolesManage               Permission = "roles.manage"
	PermUnitsView                 Permission = "units.view"
	PermUnitsManage               Permission = "units.manage"
	PermUnitsBlock                Permission = "units.block"
	PermRatesView                 Permission = "rates.view"
	PermRatesManage               Permission = "rates.manage"
	PermRatesOverride             Permission = "rates.override-restrictions"
	PermGuestsView                Permission = "guests.view"
	PermGuestsManage              Permission = "guests.manage"
	PermGuestsMerge               Permission = "guests.merge"
	PermGuestsViewDocuments       Permission = "guests.view-documents"
	PermGuestsBlacklist           Permission = "guests.blacklist"
	PermGuestsAnonymize           Permission = "guests.anonymize"
	PermReservationsView          Permission = "reservations.view"
	PermAIChatsClose              Permission = "ai-chats.close"
	PermReservationsManage        Permission = "reservations.manage"
	PermReservationsChangePrice   Permission = "reservations.change-price"
	PermFolioPostCharge           Permission = "folio.post-charge"
	PermFolioManual               Permission = "folio.manual"
	PermFolioTransfer             Permission = "folio.transfer"
	PermFolioReverse              Permission = "folio.reverse"
	PermFolioClose                Permission = "folio.close"
	PermFolioReopen               Permission = "folio.reopen"
	PermFolioPrintVoucher         Permission = "folio.print-voucher"
	PermFolioVoid                 Permission = "folio.void"
	PermFolioDiscount             Permission = "folio.discount"
	PermFolioDiscountOpen         Permission = "folio.discount-open"
	PermFolioWaiveTax             Permission = "folio.waive-tax"
	PermPaymentRecord             Permission = "payment.record"
	PermPaymentRefund             Permission = "payment.refund"
	PermPaymentRefundOtherMethod  Permission = "payment.refund-other-method"
	PermNightAuditRun             Permission = "night-audit.run"
	PermNightAuditForce           Permission = "night-audit.force"
	PermCleaningView              Permission = "cleaning.view"
	PermCleaningUpdate            Permission = "cleaning.update"
	PermCleaningAssign            Permission = "cleaning.assign"
	PermCleaningInspect           Permission = "cleaning.inspect"
	PermNotificationsView         Permission = "notifications.view"
	PermRegistrationCardView      Permission = "registration-card.view"
	PermRegistrationCardSendLink  Permission = "registration-card.send-link"
	PermRegistrationCardVoid      Permission = "registration-card.void"
	PermChannelsView              Permission = "channels.view"
	PermChannelsManage            Permission = "channels.manage"
	PermLocksView                 Permission = "locks.view"
	PermLocksManage               Permission = "locks.manage"
	PermBookingWebsiteManage      Permission = "booking-website.manage"
	PermBookingWebsitePublish     Permission = "booking-website.publish"
	PermBookingWebsiteAPI         Permission = "booking-website.api"
	PermBookingWebsitePaymentMode Permission = "booking-website.payment-mode"
	PermConciergeManage           Permission = "concierge.manage"
	PermUnitOwnersView            Permission = "unit-owners.view"
	PermUnitOwnersManage          Permission = "unit-owners.manage"
	PermAccountingManage          Permission = "accounting.manage"
	PermEInvoiceView              Permission = "einvoice.view"
	PermEInvoiceManage            Permission = "einvoice.manage"
	PermPayoutsView               Permission = "payouts.view"
	PermOwnerStatementsView       Permission = "owner-statements.view"
	PermOwnerStatementsManage     Permission = "owner-statements.manage"
	PermGuestRequestsView         Permission = "guest-requests.view"
	PermGuestRequestsManage       Permission = "guest-requests.manage"
	PermGuestRequestsResolve      Permission = "guest-requests.resolve"
	PermReportsView               Permission = "reports.view"
	PermReportsViewDocuments      Permission = "reports.view-documents"
	PermCompanyView               Permission = "company.view"
	PermCompanyCreditOverride     Permission = "company.credit-override"
	PermCompanyManage             Permission = "company.manage"
	PermCityLedgerInvoice         Permission = "city-ledger.invoice"
	PermCityLedgerCreditNote      Permission = "city-ledger.credit-note"
	PermCityLedgerPayment         Permission = "city-ledger.payment"
	PermCityLedgerAllocate        Permission = "city-ledger.allocate"
	PermEventsView                Permission = "events.view"
	PermEventsManage              Permission = "events.manage"
	PermFacilitiesBook            Permission = "facilities.book"
)

func AllPermissions() []Permission {
	return []Permission{
		PermOnboardingManage, PermSettingsManage, PermStaffView, PermStaffManage, PermRolesManage,
		PermUnitsView, PermUnitsManage, PermUnitsBlock,
		PermRatesView, PermRatesManage, PermRatesOverride,
		PermGuestsView, PermGuestsManage, PermGuestsMerge, PermGuestsViewDocuments, PermGuestsBlacklist, PermGuestsAnonymize,
		PermReservationsView, PermReservationsManage, PermReservationsChangePrice, PermAIChatsClose,
		PermFolioPostCharge, PermFolioManual, PermFolioTransfer, PermFolioReverse, PermFolioClose, PermFolioReopen, PermFolioPrintVoucher, PermFolioVoid, PermFolioDiscount, PermFolioDiscountOpen, PermFolioWaiveTax,
		PermPaymentRecord, PermPaymentRefund, PermPaymentRefundOtherMethod,
		PermNightAuditRun, PermNightAuditForce,
		PermCleaningView, PermCleaningUpdate, PermCleaningAssign, PermCleaningInspect,
		PermNotificationsView,
		PermRegistrationCardView, PermRegistrationCardSendLink, PermRegistrationCardVoid,
		PermChannelsView, PermChannelsManage,
		PermLocksView, PermLocksManage,
		PermBookingWebsiteManage, PermBookingWebsitePublish, PermBookingWebsiteAPI, PermBookingWebsitePaymentMode,
		PermConciergeManage,
		PermUnitOwnersView, PermUnitOwnersManage,
		PermAccountingManage, PermEInvoiceView, PermEInvoiceManage,
		PermPayoutsView, PermOwnerStatementsView, PermOwnerStatementsManage,
		PermReportsView, PermReportsViewDocuments,
		PermGuestRequestsView, PermGuestRequestsManage, PermGuestRequestsResolve,
		PermCompanyView, PermCompanyManage, PermCompanyCreditOverride, PermCityLedgerInvoice, PermCityLedgerCreditNote, PermCityLedgerPayment, PermCityLedgerAllocate,
		PermEventsView, PermEventsManage, PermFacilitiesBook,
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
			PermAccountingManage, PermEInvoiceView, PermEInvoiceManage,
			PermSettingsManage, PermStaffView, PermStaffManage,
			PermUnitsView, PermUnitsManage, PermUnitsBlock,
			PermRatesView, PermRatesManage, PermRatesOverride,
			PermGuestsView, PermGuestsManage, PermGuestsMerge, PermGuestsViewDocuments, PermGuestsBlacklist,
			PermReservationsView, PermReservationsManage, PermReservationsChangePrice,
			PermFolioPostCharge, PermFolioManual, PermFolioTransfer, PermFolioReverse, PermFolioClose, PermFolioReopen, PermFolioPrintVoucher, PermFolioVoid, PermFolioDiscount, PermFolioDiscountOpen, PermFolioWaiveTax,
			PermPaymentRecord, PermPaymentRefund, PermPaymentRefundOtherMethod,
			PermNightAuditRun, PermNightAuditForce,
			PermCleaningView, PermCleaningUpdate, PermCleaningAssign, PermCleaningInspect,
			PermNotificationsView,
			PermRegistrationCardView, PermRegistrationCardSendLink, PermRegistrationCardVoid,
			PermChannelsView, PermChannelsManage,
			PermLocksView, PermLocksManage,
			PermConciergeManage,
			PermUnitOwnersView, PermUnitOwnersManage,
			PermOwnerStatementsView, PermOwnerStatementsManage,
			PermReportsView, PermReportsViewDocuments,
			PermGuestRequestsView, PermGuestRequestsManage, PermGuestRequestsResolve,
			PermCompanyView, PermCompanyManage, PermCompanyCreditOverride, PermCityLedgerInvoice, PermCityLedgerCreditNote, PermCityLedgerPayment, PermCityLedgerAllocate,
			PermEventsView, PermEventsManage, PermFacilitiesBook,
		}
	case RoleOperations:
		return []Permission{
			PermGuestRequestsView, PermGuestRequestsManage, PermGuestRequestsResolve,
			PermUnitsView, PermUnitsBlock, PermRatesView,
			PermGuestsView, PermGuestsManage, PermGuestsViewDocuments,
			PermReservationsView, PermReservationsManage,
			PermFolioPostCharge, PermFolioClose, PermFolioPrintVoucher, PermFolioDiscount, PermFolioWaiveTax,
			PermPaymentRecord, PermPaymentRefund, PermNightAuditRun,
			PermCleaningView, PermCleaningUpdate, PermCleaningAssign, PermCleaningInspect,
			PermNotificationsView,
			PermRegistrationCardView, PermRegistrationCardSendLink,
			PermLocksView,
			PermCompanyView,
			PermEventsView, PermEventsManage, PermFacilitiesBook,
		}
	case RoleCleaning:
		return []Permission{PermUnitsView, PermCleaningView, PermCleaningUpdate, PermNotificationsView, PermGuestRequestsView, PermGuestRequestsResolve}
	case RoleFinance:
		return []Permission{
			PermEInvoiceView, PermEInvoiceManage,
			PermGuestsView, PermReservationsView, PermReservationsChangePrice,
			PermFolioPostCharge, PermFolioManual, PermFolioTransfer, PermFolioReverse, PermFolioClose, PermFolioReopen, PermFolioPrintVoucher, PermFolioVoid, PermFolioDiscount, PermFolioDiscountOpen, PermFolioWaiveTax,
			PermPaymentRecord, PermPaymentRefund, PermPaymentRefundOtherMethod,
			PermNotificationsView,
			PermUnitOwnersView,
			PermOwnerStatementsView, PermOwnerStatementsManage,
			PermReportsView,
			PermCompanyView, PermCompanyManage, PermCityLedgerInvoice, PermCityLedgerCreditNote, PermCityLedgerPayment, PermCityLedgerAllocate,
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
