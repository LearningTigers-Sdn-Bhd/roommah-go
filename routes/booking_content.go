package routes

import (
	"go.laravel.com/routing"

	"app/handlers/admin/adminbookingregistry"
	"app/handlers/booking/bookinggalleries"
	"app/handlers/booking/bookingpolicies"
	"app/handlers/booking/bookingregistry"
	"app/models"
)

func registerBookingContentSettings(route *routing.Router) {
	route.Middleware(can(models.PermBookingWebsiteManage)).Group(func(route *routing.Router) {
		route.Get("/cancellation-policy", bookingpolicies.Edit).Name("booking-website.cancellation-policy.edit")
		route.Put("/cancellation-policy", bookingpolicies.Update).Name("booking-website.cancellation-policy.update")
		route.Get("/registry", bookingregistry.Edit).Name("booking-website.registry.edit")
		route.Put("/registry/{entry}", bookingregistry.Update).Name("booking-website.registry.update")
		route.Post("/registry/nearby", bookingregistry.StoreNearby).Name("booking-website.registry.nearby.store")
		route.Get("/units/{unitType}/photos", bookinggalleries.Index).Name("booking-website.photos.index")
		route.Post("/units/{unitType}/photos", bookinggalleries.Store).Name("booking-website.photos.store")
		route.Put("/units/{unitType}/photos/{photo}", bookinggalleries.Update).Name("booking-website.photos.update")
		route.Get("/units/{unitType}/photos/{photo}/image", bookinggalleries.StaffImage).Name("booking-website.photos.image")
		route.Put("/units/{unitType}/amenities/{entry}", bookingregistry.UpdateUnitAmenity).Name("booking-website.unit-amenities.update")
	})
}

func registerBookingRegistryAdminWrites(route *routing.Router) {
	route.Post("/booking-registry/entries", adminbookingregistry.Store).Name("admin.booking-registry.entries.store")
	route.Put("/booking-registry/entries/{entry}", adminbookingregistry.Update).Name("admin.booking-registry.entries.update")
	route.Post("/booking-registry/categories", adminbookingregistry.StoreCategory).Name("admin.booking-registry.categories.store")
	route.Put("/booking-registry/categories/{category}", adminbookingregistry.UpdateCategory).Name("admin.booking-registry.categories.update")
}
