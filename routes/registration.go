package routes

import (
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/handlers/access/emailverificationnotifications"
	"app/handlers/access/emailverifications"
	"app/handlers/onboarding/registrations"
)

func registerRegistrationRoutes(route *routing.Router) {
	route.Get("/register", registrations.Create).Name("register")
	route.Middleware(middleware.ThrottlePerMinute(5).WithBucket("property-sign-up")).
		Post("/register", registrations.Store).Name("register.store")
}

func registerVerificationRoutes(route *routing.Router) {
	route.Get("/email/verify", emailverifications.Show).Name("verification.notice")
	route.Middleware(middleware.ThrottlePerMinute(6).WithBucket("staff-verification")).
		Get("/email/verify/{id}/{hash}", emailverifications.Update).Name("verification.verify")
	route.Middleware(middleware.ThrottlePerMinute(3).WithBucket("staff-verification-resend")).
		Post("/email/verification-notification", emailverificationnotifications.Store).Name("verification.send")
}
