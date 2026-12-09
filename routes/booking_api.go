package routes

import (
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"time"

	"app/handlers/booking/bookingapi"
	"app/handlers/booking/bookingreturns"
)

func registerBookingAPI(route *routing.Router) {
	route.Prefix("/booking/{code}").Group(func(route *routing.Router) {
		route.Post("/payment-return/{hold}", bookingreturns.Store).Name("booking.payment.callback").
			Middleware(middleware.ThrottlePerMinute(30).WithBucket("booking-callback"), middleware.ValidateSignature{})
		route.Options("", bookingapi.Preflight).Middleware(middleware.ThrottlePerMinute(120).WithBucket("booking-cors"))
		route.Options("/{path...}", bookingapi.Preflight).Middleware(middleware.ThrottlePerMinute(120).WithBucket("booking-cors"))
		route.Get("/ai/messages", bookingapi.AIHistory).
			Middleware(bookingapi.Access{Limit: 60, Bucket: "booking-ai-history"}).Name("booking.ai.messages.show")
		route.Post("/ai/messages", bookingapi.AIMessage).Limits(aiMessageLimits).
			Middleware(bookingapi.Access{Limit: 120, Bucket: "booking-ai-message"}).Name("booking.ai.messages.store")
		route.Get("", bookingapi.Content).Middleware(bookingapi.Access{Limit: 120, Bucket: "booking-content"}).Name("booking.content")
		route.Get("/availability", bookingapi.Index).Middleware(bookingapi.Access{Limit: 120, Bucket: "booking-offers"}).Name("booking.availability")
		route.Post("/quote", bookingapi.Quote).Middleware(bookingapi.Access{Limit: 120, Bucket: "booking-quote"}).Name("booking.quote")
		route.Post("/bookings/find", bookingapi.FindBooking).
			Middleware(middleware.ThrottlePer(10, 5*time.Minute).WithBucket("booking-lookup-ip"),
				bookingapi.Access{Limit: 10, Bucket: "booking-lookup"}).Name("booking.find")
		route.Post("/holds", bookingapi.Store).Middleware(bookingapi.Access{Limit: 30, Bucket: "booking-hold-create"}).Name("booking.holds.store")
		route.Post("/holds/{hold}/payment", bookingapi.Payment).Middleware(bookingapi.Access{Limit: 10, Bucket: "booking-payment"}).Name("booking.holds.payment")
		route.Post("/holds/{hold}/confirm", bookingapi.Confirm).Middleware(bookingapi.Access{Limit: 30, Bucket: "booking-confirm"}).Name("booking.holds.confirm")
		route.Get("/holds/{hold}", bookingapi.Show).Middleware(bookingapi.Access{Limit: 60, Bucket: "booking-hold"}).Name("booking.holds.show")
		route.Get("/holds/{hold}/cancellation", bookingapi.PreviewCancellation).
			Middleware(bookingapi.Access{Limit: 30, Bucket: "booking-cancellation-preview"}).Name("booking.api.cancellation.show")
		route.Post("/holds/{hold}/cancellation", bookingapi.Cancel).
			Middleware(bookingapi.Access{Limit: 10, Bucket: "booking-cancellation"}).Name("booking.api.cancellation.store")
		route.Delete("/holds/{hold}", bookingapi.Destroy).Middleware(bookingapi.Access{Limit: 60, Bucket: "booking-hold"}).Name("booking.holds.destroy")
	})
}
