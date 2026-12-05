package routes

import (
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/handlers/booking/bookingcancellations"
	"app/handlers/booking/bookinggalleries"
	"app/handlers/booking/bookingmanage"
	"app/handlers/booking/bookingreturns"
	"app/handlers/booking/bookingsite"
)

func registerBookingWeb(route *routing.Router) {
	route.Get("/book/{code}/units/{unitType}/photos/{photo}", bookinggalleries.PublicImage).Name("booking.site.unit-photo").
		Middleware(middleware.ThrottlePerMinute(60).WithBucket("booking-site-unit-photo"))
	route.Get("/book/{code}", bookingsite.Show).Name("booking.site").
		Middleware(middleware.ThrottlePerMinute(60).WithBucket("booking-site"))
	route.Get("/book/{code}/image", bookingsite.Image).Name("booking.site.image").
		Middleware(middleware.ThrottlePerMinute(60).WithBucket("booking-site-image"))
	route.Get("/book/{code}/payment-return/{hold}", bookingreturns.Show).Name("booking.payment.return").
		Middleware(middleware.ThrottlePerMinute(30).WithBucket("booking-return"), middleware.ValidateSignature{})
	route.Get("/book/{code}/manage/{hold}", bookingmanage.Show).Name("booking.manage").
		Middleware(middleware.ThrottlePerMinute(30).WithBucket("booking-manage"), middleware.ValidateSignature{})
	route.Post("/book/{code}/manage/{hold}/cancellation", bookingcancellations.Store).Name("booking.cancellation").
		Middleware(middleware.ThrottlePerMinute(10).WithBucket("booking-cancel"), middleware.ValidateSignature{})
}
