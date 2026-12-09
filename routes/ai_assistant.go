package routes

import (
	"go.laravel.com/routing"

	"app/features"
	"app/guards"
	"app/handlers/admin/adminaiconnections"
	"app/handlers/admin/adminaiscopes"
	"app/handlers/admin/adminchatapi"
	"app/handlers/settings/aiassistantcapabilities"
	"app/handlers/settings/aiassistantcaps"
	"app/handlers/settings/aiassistanthandover"
	"app/handlers/settings/aiassistantkeys"
	"app/handlers/settings/aiassistantkeytests"
	"app/handlers/settings/aiassistantplaces"
	"app/handlers/settings/aiassistantscopes"
	"app/handlers/settings/aiassistantsettings"
	"app/handlers/settings/aiassistantusage"
	"app/models"
)

func registerAIAssistantRoutes(route *routing.Router) {
	route.Middleware(guards.RequireFeature{Flag: features.AiAssistant}, can(models.PermSettingsManage)).Group(func(route *routing.Router) {
		route.Get("/settings/ai-assistant", aiassistantsettings.Index).Name("settings.ai-assistant.index")
		route.Get("/settings/ai-assistant/places", aiassistantplaces.Index).Name("settings.ai-assistant.places")
		route.Get("/settings/ai-assistant/capabilities", aiassistantcapabilities.Index).Name("settings.ai-assistant.capabilities")
		route.Get("/settings/ai-assistant/usage", aiassistantusage.Index).Name("settings.ai-assistant.usage")
		route.Put("/settings/ai-assistant/key", aiassistantkeys.Update).Name("settings.ai-assistant.key.update")
		route.Delete("/settings/ai-assistant/key", aiassistantkeys.Destroy).Name("settings.ai-assistant.key.destroy")
		route.Post("/settings/ai-assistant/key/test", aiassistantkeytests.Store).Name("settings.ai-assistant.key.test")
		route.Put("/settings/ai-assistant/monthly-cap", aiassistantcaps.Update).Name("settings.ai-assistant.monthly-cap.update")
		route.Put("/settings/ai-assistant/handover-message", aiassistanthandover.Update).Name("settings.ai-assistant.handover-message.update")
		route.Put("/settings/ai-assistant/scopes", aiassistantscopes.Update).Name("settings.ai-assistant.scopes.update")
	})
}

func registerAdminAIAssistantReads(route *routing.Router) {
	route.Get("/properties/{code}/chat-api", adminchatapi.Index).Name("admin.properties.chat-api.index")
}

func registerAdminAIAssistantWrites(route *routing.Router) {
	route.Put("/properties/{code}/ai-scopes/{scope}", adminaiscopes.Update).Name("admin.properties.ai-scopes.update")
	route.Post("/properties/{code}/chat-api/connections", adminaiconnections.Store).Name("admin.properties.chat-api.connections.store")
	route.Delete("/properties/{code}/chat-api/connections/{connection}", adminaiconnections.Destroy).Name("admin.properties.chat-api.connections.destroy")
}
