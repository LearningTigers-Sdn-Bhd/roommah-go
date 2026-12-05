package services

import (
	"context"
	"log/slog"
	"strings"
	"sync"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

var (
	curlecWarnOnce  sync.Once
	channexWarnOnce sync.Once
)

type Services struct {
	SupportRequireTwoFactor bool
	CurlecAccount           string
	CurlecBaseURL           string
	CurlecTestKeyID         string
	CurlecTestKeySecret     string
	CurlecTestWebhookSecret string
	Curlec                  CurlecGateway

	ChannexBaseURL       string
	ChannexAPIKey        string
	ChannexGroupID       string
	ChannexWebhookSecret string
	Channex              ChannexGateway
}

func New(env *config.Env, app *laravel.App) Services {
	baseURL := env.String("CURLEC_BASE_URL", "https://api.razorpay.com")
	keyID := strings.TrimSpace(env.String("CURLEC_TEST_KEY_ID", ""))
	keySecret := strings.TrimSpace(env.String("CURLEC_TEST_KEY_SECRET", ""))
	webhookSecret := strings.TrimSpace(env.String("CURLEC_TEST_WEBHOOK_SECRET", ""))

	chBaseURL := env.String("CHANNEX_BASE_URL", "https://staging.channex.io/api/v1")
	chAPIKey := strings.TrimSpace(env.String("CHANNEX_API_KEY", ""))
	chGroupID := strings.TrimSpace(env.String("CHANNEX_GROUP_ID", ""))
	chWebhookSecret := strings.TrimSpace(env.String("CHANNEX_WEBHOOK_SECRET", ""))

	svc := Services{
		SupportRequireTwoFactor: env.Bool("SUPPORT_REQUIRE_2FA", false),
		CurlecAccount:           env.String("CURLEC_ACCOUNT", "primary"),
		CurlecBaseURL:           baseURL,
		CurlecTestKeyID:         keyID,
		CurlecTestKeySecret:     keySecret,
		CurlecTestWebhookSecret: webhookSecret,
		Curlec:                  NewHTTPCurlecGateway(baseURL, keyID, keySecret),

		ChannexBaseURL:       chBaseURL,
		ChannexAPIKey:        chAPIKey,
		ChannexGroupID:       chGroupID,
		ChannexWebhookSecret: chWebhookSecret,
		Channex:              NewHTTPChannexGateway(chBaseURL, chAPIKey),
	}
	if env.String("APP_ENV", "local") != "testing" {
		if !svc.CurlecConfigured() {
			curlecWarnOnce.Do(func() {
				slog.Warn("Online payments are off: Curlec keys are not set.")
			})
		}
		if !svc.ChannexConfigured() {
			channexWarnOnce.Do(func() {
				slog.Warn("Channel manager is off: Channex keys are not set.")
			})
		}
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

func (s *Services) ChannexConfigured() bool {
	return s != nil &&
		strings.TrimSpace(s.ChannexAPIKey) != "" &&
		strings.TrimSpace(s.ChannexGroupID) != "" &&
		strings.TrimSpace(s.ChannexWebhookSecret) != "" &&
		s.Channex != nil
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
