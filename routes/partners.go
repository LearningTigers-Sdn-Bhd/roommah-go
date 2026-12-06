package routes

import (
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/guards"
	"app/handlers/admin/adminpartnermoves"
	"app/handlers/admin/adminpartners"
	"app/handlers/pages/partnerinvitations"
	"app/handlers/pages/partnerjoins"
	"app/handlers/partners/partnerproperties"
	"app/handlers/partners/partnerpropertybatches"
)

func registerPublicPartnerRoutes(route *routing.Router) {
	route.Get("/join/{code}", partnerjoins.Show).Name("partner.join")
	route.Get("/partner-invitations/{token}", partnerinvitations.Show).Name("partner.invitation.show")
	route.Middleware(middleware.ThrottlePerMinute(6).WithBucket("partner-invitation")).
		Post("/partner-invitations/{token}", partnerinvitations.Store).Name("partner.invitation.store")
}

func registerAdminPartnerReads(route *routing.Router) {
	route.Get("/partners", adminpartners.Index).Name("admin.partners.index")
	route.Get("/properties/{code}/partner", adminpartnermoves.Edit).Name("admin.properties.partner.edit")
}

func registerAdminPartnerWrites(route *routing.Router) {
	route.Post("/partners", adminpartners.Store).Name("admin.partners.store")
	route.Put("/partners/{partner}", adminpartners.Update).Name("admin.partners.update")
	route.Post("/partners/{partner}/property-batches", partnerpropertybatches.Store).Name("admin.partners.property-batches.store")
	route.Put("/properties/{code}/partner", adminpartnermoves.Update).Name("admin.properties.partner.update")
}

func registerPartnerRoutes(route *routing.Router) {
	route.Prefix("/partner").Middleware(guards.RequirePartner{}).Group(func(route *routing.Router) {
		route.Get("", partnerproperties.Index).Name("partner.properties.index")
		route.Get("/properties/{code}", partnerproperties.Show).Name("partner.properties.show")
		route.Post("/property-batches", partnerpropertybatches.Store).Name("partner.property-batches.store")
	})
}
