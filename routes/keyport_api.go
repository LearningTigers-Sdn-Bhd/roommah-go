package routes

import (
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/guards"
	"app/handlers/doorlocks/keyportjobclaims"
	"app/handlers/doorlocks/keyportjobresults"
	"app/handlers/doorlocks/keyportpairings"
	"app/handlers/doorlocks/keyportunpairs"
	"app/models"
)

func registerKeyportAPI(route *routing.Router) {
	route.Prefix("/keyport/v1").Middleware(guards.EnsureKeyportVersion{}).Group(func(route *routing.Router) {
		route.Post("/pair", keyportpairings.Store).
			Limits(web.Limits{Body: 16 << 10}).
			Middleware(middleware.ThrottlePerMinute(10).WithBucket("keyport-pair")).
			Name("keyport.pair")

		route.Middleware(
			guards.RequireAPIToken{Ability: models.APIAbilityKeyport},
			guards.RequireKeyportDevice{},
		).Group(func(route *routing.Router) {
			route.Post("/unpair", keyportunpairs.Store).
				Limits(web.Limits{Body: 4 << 10}).
				Name("keyport.unpair")
			route.Post("/jobs/claim", keyportjobclaims.Store).
				Limits(web.Limits{Body: 16 << 10}).
				Middleware(guards.IdempotentAPIWrite{}).
				Name("keyport.jobs.claim")
			route.Post("/jobs/{job}/result", keyportjobresults.Store).
				Limits(web.Limits{Body: 16 << 10}).
				Middleware(guards.IdempotentAPIWrite{}).
				Name("keyport.jobs.result")
		})
	})
}
