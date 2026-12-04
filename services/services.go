package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	SupportRequireTwoFactor bool
	CurlecAccount           string
	CurlecTestKeyID         string
	CurlecTestKeySecret     string
	CurlecTestWebhookSecret string
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		SupportRequireTwoFactor: env.Bool("SUPPORT_REQUIRE_2FA", false),
		CurlecAccount:           env.String("CURLEC_ACCOUNT", "primary"),
		CurlecTestKeyID:         env.String("CURLEC_TEST_KEY_ID", ""),
		CurlecTestKeySecret:     env.String("CURLEC_TEST_KEY_SECRET", ""),
		CurlecTestWebhookSecret: env.String("CURLEC_TEST_WEBHOOK_SECRET", ""),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
