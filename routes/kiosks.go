package routes

import (
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/features"
	"app/guards"
	"app/handlers/kiosk/kioskbookings"
	"app/handlers/kiosk/kioskcards"
	"app/handlers/kiosk/kioskcheckins"
	"app/handlers/kiosk/kioskcheckouts"
	"app/handlers/kiosk/kioskconfigs"
	"app/handlers/kiosk/kioskeligibility"
	"app/handlers/kiosk/kioskfolios"
	"app/handlers/kiosk/kioskguests"
	"app/handlers/kiosk/kioskidentities"
	"app/handlers/kiosk/kioskkeys"
	"app/handlers/kiosk/kioskpairings"
	"app/handlers/kiosk/kioskregcards"
	"app/handlers/kiosk/kioskstatus"
	"app/handlers/kiosk/kioskwalkinquotes"
	"app/handlers/kiosk/kioskwalkins"
	"app/handlers/settings/kioskrevocations"
	"app/handlers/settings/kiosks"
	"app/handlers/settings/kiosksettings"
	"app/models"
)

func registerKioskSettings(route *routing.Router) {
	route.Prefix("/settings/kiosks").
		Middleware(guards.RequireFeature{Flag: features.Kiosks}, can(models.PermSettingsManage)).
		Group(func(route *routing.Router) {
			route.Get("", kiosks.Index).Name("settings.kiosks.index")
			route.Post("", kiosks.Store).Name("settings.kiosks.store")
			route.Put("/settings", kiosksettings.Update).Name("settings.kiosks.update")
			route.Post("/{kiosk}/revoke", kioskrevocations.Store).Where("kiosk", routing.Number).Name("settings.kiosks.revoke")
		})
}

func registerKioskAPI(route *routing.Router) {
	route.Prefix("/kiosk/v1").Group(func(route *routing.Router) {
		route.Post("/pair", kioskpairings.Store).
			Middleware(guards.KioskPairRateLimit{}).
			Name("api.kiosk.pair")

		route.Middleware(
			guards.RequireAPIToken{Ability: models.APIAbilityKiosk, UnauthorizedCode: "kiosk_unauthorized"},
			guards.RequireKioskDevice{},
		).Group(func(route *routing.Router) {
			route.Get("/me", kioskstatus.Show).Name("api.kiosk.me")
			route.Get("/config", kioskconfigs.Show).Name("api.kiosk.config")
			route.Post("/bookings/find", kioskbookings.Store).Name("api.kiosk.bookings.find")
			route.Post("/cards/lookup", kioskcards.Store).Name("api.kiosk.cards.lookup")
			route.Post("/walk-in/quote", kioskwalkinquotes.Store).
				Middleware(guards.KioskWalkInRateLimit{}).
				Name("api.kiosk.walk-in.quote")

			route.Get("/stays/{stay}/registration-card", kioskregcards.Show).Name("api.kiosk.stays.registration-card")
			route.Get("/stays/{stay}/eligibility", kioskeligibility.Show).Name("api.kiosk.stays.eligibility")
			route.Get("/stays/{stay}/key", kioskkeys.Show).Name("api.kiosk.stays.key")
			route.Get("/stays/{stay}/folio", kioskfolios.Show).Name("api.kiosk.stays.folio")

			route.Post("/stays/{stay}/check-in", kioskcheckins.Store).
				Middleware(guards.RequireKioskCheckInReplayAccess{}, guards.IdempotentAPIWrite{}).
				Name("api.kiosk.stays.check-in")

			route.Middleware(guards.IdempotentAPIWrite{}).Group(func(route *routing.Router) {
				route.Post("/walk-in/book", kioskwalkins.Store).
					Middleware(guards.KioskWalkInRateLimit{}).
					Name("api.kiosk.walk-in.book")
				route.Post("/stays/{stay}/identity", kioskidentities.Store).Name("api.kiosk.stays.identity")
				route.Post("/stays/{stay}/guest", kioskguests.Store).Name("api.kiosk.stays.guest")
				route.Post("/stays/{stay}/registration-card/sign", kioskregcards.Store).
					Limits(web.Limits{Body: 1 << 20}).
					Name("api.kiosk.stays.registration-card.sign")
				route.Post("/stays/{stay}/cards", kioskcards.Store).Name("api.kiosk.stays.cards")
				route.Post("/stays/{stay}/check-out", kioskcheckouts.Store).Name("api.kiosk.stays.check-out")
			})
		})
	})
}
