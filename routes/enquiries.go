package routes

import (
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/handlers/admin/adminenquiries"
	"app/handlers/admin/adminotachecklists"
	"app/handlers/pages/contact"
)

func registerPublicContactRoutes(route *routing.Router) {
	route.Get("/contact", contact.Show).Name("contact.show")
	route.Middleware(middleware.ThrottlePerMinute(5).WithBucket("contact-enquiry")).Post("/contact", contact.Store).Name("contact.store")
}

func registerAdminEnquiryReads(route *routing.Router) {
	route.Get("/enquiries", adminenquiries.Index).Name("admin.enquiries.index")
	route.Get("/enquiries/{enquiry}", adminenquiries.Show).Name("admin.enquiries.show")
	route.Get("/properties/{code}/ota-checklist", adminotachecklists.Edit).Name("admin.ota-checklist.edit")
}

func registerAdminEnquiryWrites(route *routing.Router) {
	route.Put("/enquiries/{enquiry}", adminenquiries.Update).Name("admin.enquiries.update")
	route.Put("/properties/{code}/ota-checklist/{ota}", adminotachecklists.Update).Name("admin.ota-checklist.update")
}
