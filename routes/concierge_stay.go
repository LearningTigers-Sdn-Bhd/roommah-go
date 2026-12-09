package routes

import (
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/guards"
	"app/handlers/guests/guestconcierge"
)

const conciergeStayPath = "/guest/{code}/stays/{stay}"

func registerConciergeStayActions(route *routing.Router) {
	route.Prefix(conciergeStayPath).Group(func(route *routing.Router) {
		route.Post("/check-in", guestconcierge.CheckIn).Name("guest.concierge.check-in")
		route.Post("/check-out-request", guestconcierge.RequestCheckOut).Name("guest.concierge.check-out-request")
		route.Post("/refund-request", guestconcierge.RequestRefund).Name("guest.concierge.refund-request")
		route.Post("/payment", guestconcierge.StartPayment).Name("guest.concierge.payments.store")
		route.Get("/e-invoice", guestconcierge.ShowEInvoice).Name("guest.concierge.e-invoice.show")
		route.Post("/e-invoice", guestconcierge.RequestEInvoice).Name("guest.concierge.e-invoice.store")
	})
}

func registerConciergePaymentReturn(route *routing.Router) {
	route.Middleware(middleware.ThrottlePerMinute(12).WithBucket("concierge-payment-return"), guards.VerifyGuestStayLink{AllowCheckedOut: true}).
		Post(conciergeStayPath+"/payment-return", guestconcierge.PaymentReturn).Name("guest.concierge.payments.return")
}
