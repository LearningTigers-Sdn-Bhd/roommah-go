package routes

import (
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"
	"time"

	"app/guards"
	"app/handlers/booking/bookingapi"
	"app/handlers/guests/conciergewalkins"
	"app/handlers/guests/guestaimessages"
	"app/handlers/operations/staffaimessages"
)

const guestStayChatPath = "/guest/{code}/stays/{stay}/ai/messages"

var aiMessageLimits = web.Limits{Body: 32 << 10}

func registerPublicAIRoutes(route *routing.Router) {
	route.Prefix("/stay/{code}").Middleware(middleware.ThrottlePerMinute(40).WithBucket("concierge-lobby")).Group(func(route *routing.Router) {
		route.Get("", guestaimessages.Lobby).Name("concierge.lobby")
		route.Get("/walk-in", conciergewalkins.Index).Name("concierge.walk-in.index")
		route.Get("/walk-in/details", conciergewalkins.Create).Name("concierge.walk-in.create")
		route.Middleware(middleware.ThrottlePer(6, 10*time.Minute).WithBucket("concierge-walk-in")).
			Post("/walk-in", conciergewalkins.Store).Limits(aiMessageLimits).Name("concierge.walk-in.store")
		route.Get("/ai/messages", guestaimessages.LobbyHistory).Name("concierge.messages.show")
		route.Post("/ai/messages", guestaimessages.LobbyStore).Limits(aiMessageLimits).Name("concierge.messages.store")
		route.Get("/quote/{quote}", bookingapi.ShowConciergeQuote).Middleware(bookingapi.ConciergeQuoteAccess{}).
			Name("concierge.quotes.show")
	})
	route.Middleware(middleware.ThrottlePerMinute(40).WithBucket("concierge-stay-chat"), guards.VerifyGuestStayLink{AllowCheckedOut: true}).
		Group(func(route *routing.Router) {
			route.Get(guestStayChatPath, guestaimessages.StayHistory).Name("guest.concierge.messages.show")
			route.Post(guestStayChatPath, guestaimessages.StayStore).Limits(aiMessageLimits).Name("guest.concierge.messages.store")
		})
}

func registerStaffAIRoutes(route *routing.Router) {
	route.Middleware(middleware.ThrottlePerMinute(35).WithBucket("staff-ai-chat")).Group(func(route *routing.Router) {
		route.Get("/ai/messages", staffaimessages.Show).Name("staff.ai.messages.show")
		route.Post("/ai/messages", staffaimessages.Store).Limits(aiMessageLimits).Name("staff.ai.messages.store")
	})
}

func registerConciergeCheckoutAPI(route *routing.Router) {
	route.Prefix("/concierge/{code}/quotes/{quote}").
		Middleware(middleware.ThrottlePerMinute(40).WithBucket("concierge-checkout"), middleware.EncryptCookies{}, bookingapi.ConciergeQuoteAccess{}).
		Group(func(route *routing.Router) {
			route.Post("/holds", bookingapi.StoreConciergeHold).Limits(aiMessageLimits).Name("concierge.quotes.holds.store")
			route.Get("/holds/{hold}", bookingapi.Show).Name("concierge.quotes.holds.show")
			route.Delete("/holds/{hold}", bookingapi.Destroy).Name("concierge.quotes.holds.destroy")
			route.Post("/holds/{hold}/payment", bookingapi.Payment).Name("concierge.quotes.holds.payment")
			route.Post("/holds/{hold}/confirm", bookingapi.Confirm).Name("concierge.quotes.holds.confirm")
		})
}
