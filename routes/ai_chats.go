package routes

import (
	"go.laravel.com/feature"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/features"
	"app/guards"
	"app/handlers/operations/aichats"
	"app/models"
)

func registerAIChatRoutes(route *routing.Router) {
	route.Prefix("/ai-chats").Middleware(guards.RequireFeature{Flag: features.AiAssistant}, can(models.PermReservationsView)).Group(func(route *routing.Router) {
		route.Get("", aichats.Index).Name("ai-chats.index")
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
