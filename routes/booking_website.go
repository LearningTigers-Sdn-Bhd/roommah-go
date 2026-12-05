package routes

import (
	"go.laravel.com/routing"

	"app/handlers/booking/bookingclients"
	"app/handlers/booking/bookingcontent"
	"app/handlers/booking/bookinghero"
	"app/handlers/booking/bookingpaymentmode"
	"app/handlers/booking/bookingplans"
	"app/handlers/booking/bookingpublication"
	"app/handlers/booking/bookingwebsite"
	"app/models"
)

func registerBookingWebsiteRoutes(route *routing.Router) {
	route.Prefix("/settings/booking-website").Group(func(route *routing.Router) {
		registerBookingContentSettings(route)
		route.Get("", bookingwebsite.Edit).Middleware(can(models.PermBookingWebsiteManage)).Name("booking-website.edit")
		route.Put("", bookingwebsite.Update).Middleware(can(models.PermBookingWebsiteManage)).Name("booking-website.update")
		route.Get("/client", bookingclients.Edit).Middleware(can(models.PermBookingWebsiteAPI)).Name("booking-website.client.edit")
		route.Post("/client", bookingclients.Store).Middleware(can(models.PermBookingWebsiteAPI)).Name("booking-website.client.store")
		route.Delete("/client", bookingclients.Destroy).Middleware(can(models.PermBookingWebsiteAPI)).Name("booking-website.client.destroy")
		route.Post("/content", bookingcontent.Store).Middleware(can(models.PermBookingWebsiteManage)).Name("booking-website.content.store")
		route.Put("/content/{item}", bookingcontent.Update).Middleware(can(models.PermBookingWebsiteManage)).Name("booking-website.content.update")
		route.Post("/hero", bookinghero.Store).Middleware(can(models.PermBookingWebsiteManage)).Name("booking-website.hero.store")
		route.Put("/rate-plans/{plan}", bookingplans.Update).Middleware(can(models.PermBookingWebsiteManage)).Name("booking-website.rate-plans.update")
		route.Put("/publication", bookingpublication.Update).Middleware(can(models.PermBookingWebsitePublish)).Name("booking-website.publication.update")
		route.Put("/payment-mode", bookingpaymentmode.Update).Middleware(can(models.PermBookingWebsitePaymentMode)).Name("booking-website.payment-mode.update")
	})
}
