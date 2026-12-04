package services

import (
	"context"
	"log/slog"
	"strings"
	"sync"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

var curlecWarnOnce sync.Once

type Services struct {
	SupportRequireTwoFactor bool
	CurlecAccount           string
	CurlecBaseURL           string
	CurlecTestKeyID         string
	CurlecTestKeySecret     string
	CurlecTestWebhookSecret string
	Curlec                  CurlecGateway
}

func New(env *config.Env, app *laravel.App) Services {
	baseURL := env.String("CURLEC_BASE_URL", "https://api.razorpay.com")
	keyID := strings.TrimSpace(env.String("CURLEC_TEST_KEY_ID", ""))
	keySecret := strings.TrimSpace(env.String("CURLEC_TEST_KEY_SECRET", ""))
	webhookSecret := strings.TrimSpace(env.String("CURLEC_TEST_WEBHOOK_SECRET", ""))

	svc := Services{
		SupportRequireTwoFactor: env.Bool("SUPPORT_REQUIRE_2FA", false),
		CurlecAccount:           env.String("CURLEC_ACCOUNT", "primary"),
		CurlecBaseURL:           baseURL,
		CurlecTestKeyID:         keyID,
		CurlecTestKeySecret:     keySecret,
		CurlecTestWebhookSecret: webhookSecret,
		Curlec:                  NewHTTPCurlecGateway(baseURL, keyID, keySecret),
	}
	if !svc.CurlecConfigured() && env.String("APP_ENV", "local") != "testing" {
		curlecWarnOnce.Do(func() {
			slog.Warn("Online payments are off: Curlec keys are not set.")
		})
	}
	return svc
}

func (s *Services) CurlecConfigured() bool {
	return s != nil &&
		strings.TrimSpace(s.CurlecTestKeyID) != "" &&
		strings.TrimSpace(s.CurlecTestKeySecret) != "" &&
		strings.TrimSpace(s.CurlecTestWebhookSecret) != "" &&
		s.Curlec != nil
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
