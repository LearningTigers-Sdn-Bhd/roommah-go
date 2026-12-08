package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/guards"
	"app/handlers/cityledger/companyportal"
	"app/handlers/cityledger/companyportalresends"
	"app/handlers/cityledger/companyportalresets"
	"app/handlers/folio/paymentproofs"
	"app/handlers/portal/portalbookings"
	"app/handlers/portal/portalcancellations"
	"app/handlers/portal/portalcompanies"
	"app/handlers/portal/portaldashboards"
	"app/handlers/portal/portalguests"
	"app/handlers/portal/portalinvoicepdfs"
	"app/handlers/portal/portallinks"
	"app/handlers/portal/portaloffers"
	"app/handlers/portal/portalproofs"
	"app/handlers/portal/portalreceipts"
	"app/handlers/portal/portalstatements"
	"app/models"
)

func registerCompanyPortalRoutes(route *routing.Router) {
	route.Prefix("/portal").Middleware(guards.EnsureCompanyUser{}, auth.RequireVerifiedEmail{}).Group(func(route *routing.Router) {
		route.Get("", portaldashboards.Index).Name("portal.index")
		route.Get("/properties", portaldashboards.Index).Name("portal.properties")
		route.Middleware(middleware.ThrottlePerMinute(20).WithBucket("company-links")).Group(func(route *routing.Router) {
			route.Post("/links/{link}/accept", portallinks.Store).Name("portal.links.accept")
			route.Post("/links/{link}/decline", portallinks.Destroy).Name("portal.links.decline")
		})
		route.Prefix("/{code}").Middleware(guards.EnsurePortalAccess{}).Group(func(route *routing.Router) {
			route.Get("", portaldashboards.Show).Name("portal.show")
			route.Get("/company", portalcompanies.Show).Name("portal.company.show")
			route.Put("/company", portalcompanies.Update).Name("portal.company.update")
			registerPortalBookings(route)
			registerPortalStatements(route)
		})
	})
}

func registerPortalBookings(route *routing.Router) {
	route.Get("/bookings", portalbookings.Index).Name("portal.bookings.index")
	route.Get("/bookings/new", portalbookings.Create).Name("portal.bookings.create")
	route.Post("/bookings", portalbookings.Store).Limits(web.Limits{Fields: 5000}).Name("portal.bookings.store")
	route.Middleware(middleware.ThrottlePerMinute(30).WithBucket("portal-offers")).
		Post("/bookings/offers", portaloffers.Store).Limits(web.Limits{Fields: 5000}).Name("portal.bookings.offers")
	route.Prefix("/bookings/{group}").Group(func(route *routing.Router) {
		route.Get("", portalbookings.Show).Name("portal.bookings.show")
		route.Get("/guests", portalbookings.Show).Name("portal.bookings.guests")
		route.Get("/payments", portalbookings.Show).Name("portal.bookings.payments")
		route.Post("/guests", portalguests.Store).Name("portal.guests.store")
		route.Put("/guests/{guest}", portalguests.Update).Name("portal.guests.update")
		route.Post("/cancel", portalcancellations.Store).Name("portal.bookings.cancel")
		route.Post("/cancellation-requests", portalcancellations.Store).Name("portal.cancellation-requests.store")
		route.Post("/payment-proofs", portalproofs.Store).Limits(web.Limits{Uploads: 11 << 20, Files: 1}).Name("portal.payment-proofs.store")
		route.Get("/payment-proofs/{proof}/file", portalproofs.Show).Name("portal.payment-proofs.file")
	})
}

func registerPortalStatements(route *routing.Router) {
	route.Prefix("/statements").Group(func(route *routing.Router) {
		route.Get("", portalstatements.Show).Name("portal.statements.show")
		route.Get("/invoices", portalstatements.Show).Name("portal.statements.invoices")
		route.Get("/payments", portalstatements.Show).Name("portal.statements.payments")
		route.Get("/slips", portalstatements.Show).Name("portal.statements.slips")
		route.Get("/pdf", portalstatements.Show).Name("portal.statements.pdf")
		route.Get("/invoices/{invoice}/pdf", portalinvoicepdfs.Show).Name("portal.invoices.pdf")
		route.Get("/payments/{payment}/receipt", portalreceipts.Show).Name("portal.payments.receipt")
		route.Post("/payment-slips", portalproofs.Store).Limits(web.Limits{Uploads: 11 << 20, Files: 1}).Name("portal.payment-slips.store")
		route.Get("/payment-slips/{proof}/file", portalproofs.Show).Name("portal.payment-slips.file")
	})
}

func registerCompanyPortalStaffRoutes(route *routing.Router) {
	const company = "/finance/city-ledger/companies/{company}"
	route.Middleware(can(models.PermCompanyView)).Get(company+"/portal", companyportal.Show).Name("finance.city-ledger.companies.portal")
	route.Middleware(can(models.PermCompanyManage)).Group(func(route *routing.Router) {
		route.Put(company+"/portal", companyportal.Update).Name("finance.city-ledger.companies.portal.update")
		route.Middleware(middleware.ThrottlePerMinute(20).WithBucket("company-portal-credentials")).Group(func(route *routing.Router) {
			route.Post(company+"/portal/resend", companyportalresends.Store).Name("finance.city-ledger.companies.portal.resend")
			route.Post(company+"/portal/reset", companyportalresets.Store).Name("finance.city-ledger.companies.portal.reset")
		})
	})
	registerPaymentProofReview(route, company+"/payment-slips/{proof}", "finance.city-ledger.payment-slips", models.PermCompanyView, models.PermCityLedgerPayment)
	registerPaymentProofReview(route, "/stay-groups/{group}/payment-proofs/{proof}", "stay-groups.payment-proofs", models.PermReservationsView, models.PermPaymentRecord)
}

func registerPaymentProofReview(route *routing.Router, path, name string, view, record models.Permission) {
	route.Middleware(can(view)).Get(path+"/file", paymentproofs.Show).Name(name + ".file")
	route.Middleware(can(record), guards.EnsurePropertyIsLive{}).Group(func(route *routing.Router) {
		route.Post(path+"/accept", paymentproofs.Store).Name(name + ".accept")
		route.Post(path+"/reject", paymentproofs.Update).Name(name + ".reject")
	})
}
