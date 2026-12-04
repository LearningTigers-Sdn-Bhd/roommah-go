package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	SupportRequireTwoFactor bool
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		SupportRequireTwoFactor: env.Bool("SUPPORT_REQUIRE_2FA", false),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
