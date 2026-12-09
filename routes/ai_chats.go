package routes

import (
	"go.laravel.com/feature"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/features"
	"app/guards"
	"app/handlers/operations/aichats"
	"app/handlers/operations/aicontactlinks"
	"app/handlers/operations/aicontacts"
	"app/models"
)

func registerAIChatRoutes(route *routing.Router) {
	route.Prefix("/ai-chats").Middleware(guards.RequireFeature{Flag: features.AiAssistant}, can(models.PermReservationsView)).Group(func(route *routing.Router) {
		route.Get("", aichats.Index).Name("ai-chats.index")
		route.Get("/contacts", aicontacts.Index).Name("ai-contacts.index")
		route.Prefix("/contacts/{contact}").Group(func(route *routing.Router) {
			route.Get("", aicontacts.Show).Name("ai-contacts.show")
			route.Get("/details", aicontacts.Details).Name("ai-contacts.details")
			route.Middleware(can(models.PermGuestsManage)).Group(func(route *routing.Router) {
				route.Post("/link", aicontactlinks.Store).Name("ai-contacts.link.store")
				route.Delete("/link", aicontactlinks.Destroy).Name("ai-contacts.link.destroy")
			})
		})
		route.Middleware(can(models.PermAIChatsClose)).Group(func(route *routing.Router) {
			route.Patch("/{thread}", aichats.Update).Name("ai-chats.update")
			route.Delete("/{thread}", aichats.Destroy).Name("ai-chats.destroy")
		})
	})
}

func aiChatsNavItem(r *web.Request, base string) *navItemProp {
	prop := guards.CurrentProperty(r)
	if prop == nil || !guards.HasPermission(r, models.PermReservationsView) {
		return nil
	}
	if active, err := feature.For(prop).Active(r, features.AiAssistant); err == nil && active {
		return &navItemProp{Label: "Chat handovers", Area: "Today", Href: base + "/ai-chats"}
	}
	return nil
}
