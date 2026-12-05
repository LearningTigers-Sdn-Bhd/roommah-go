package routes

import (
	"go.laravel.com/routing"

	"app/guards"
	"app/handlers/admin/admincommissionperiods"
	"app/handlers/admin/admincommissionrates"
	"app/handlers/admin/admincommissions"
	"app/handlers/admin/adminpayoutaccountreveals"
	"app/handlers/admin/adminpayoutadjustments"
	"app/handlers/admin/adminpayoutapprovals"
	"app/handlers/admin/adminpayouttransfers"
	"app/handlers/admin/adminpayoutvouchers"
	"app/handlers/folio/propertypayouts"
	"app/handlers/folio/propertypayoutvouchers"
	"app/handlers/settings/payoutaccounts"
	"app/models"
)

func registerAdminCommissionRoutes(route *routing.Router) {
	route.Get("/commissions", admincommissions.Index).Name("admin.commissions.index")
	route.Get("/commissions/export", admincommissions.Export).Name("admin.commissions.exports.index")
	route.Get("/settings/commissions", admincommissionrates.Index).Name("admin.commissions.rates.index")
	route.Get("/properties/{code}/commissions", admincommissionperiods.Index).Name("admin.commissions.periods.index")
	route.Get("/commissions/vouchers", adminpayoutvouchers.Index).Name("admin.commissions.vouchers.index")
	route.Get("/commissions/vouchers/{voucher}", adminpayoutvouchers.Show).Name("admin.commissions.vouchers.show")
	route.Middleware(guards.RequireSupportTwoFactor{}).Group(func(route *routing.Router) {
		route.Post("/settings/commissions", admincommissionrates.Store).Name("admin.commissions.rates.store")
		route.Post("/properties/{code}/commissions", admincommissionperiods.Store).Name("admin.commissions.periods.store")
		route.Put("/properties/{code}/commissions/{period}", admincommissionperiods.Update).Name("admin.commissions.periods.update")
		route.Delete("/properties/{code}/commissions/{period}", admincommissionperiods.Destroy).Name("admin.commissions.periods.destroy")
		route.Post("/commissions/vouchers/{voucher}/adjustments", adminpayoutadjustments.Store).Name("admin.commissions.vouchers.adjustments.store")
		route.Post("/commissions/vouchers/{voucher}/approvals", adminpayoutapprovals.Store).Name("admin.commissions.vouchers.approvals.store")
		route.Post("/commissions/vouchers/{voucher}/transfers", adminpayouttransfers.Store).Name("admin.commissions.vouchers.transfers.store")
		route.Post("/commissions/vouchers/{voucher}/account-reveals", adminpayoutaccountreveals.Store).Name("admin.commissions.vouchers.account-reveals.store")
	})
}

func registerPropertyPayoutRoutes(route *routing.Router) {
	route.Prefix("/finance/payouts").Middleware(can(models.PermPayoutsView)).Group(func(route *routing.Router) {
		route.Get("", propertypayouts.Index).Name("payouts.index")
		route.Get("/export", propertypayouts.Export).Name("payouts.exports.index")
		route.Get("/vouchers", propertypayoutvouchers.Index).Name("payouts.vouchers.index")
		route.Get("/vouchers/{voucher}", propertypayoutvouchers.Show).Name("payouts.vouchers.show")
		route.Middleware(can(models.PermSettingsManage)).Put("/account", payoutaccounts.Update).Name("payouts.account.update")
	})
}
