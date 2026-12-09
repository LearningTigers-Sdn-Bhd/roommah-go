package services

import (
	"app/integrations/bukku"
	"app/integrations/channex"
	"app/integrations/curlec"
	"app/integrations/myinvois"
	"app/integrations/openai"
	"app/integrations/outgoingwebhooks"
	"app/integrations/ttlock"
	"context"
	"log/slog"
	"net/http"
	"strings"
	"sync"

	"app/models"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

var (
	curlecWarnOnce  sync.Once
	channexWarnOnce sync.Once
	ttlockWarnOnce  sync.Once
)

type Services struct {
	SendOutgoingWebhook     func(*http.Request) (int, error)
	Bukku                   bukku.Gateway
	MyInvois                myinvois.Gateway
	OpenAI                  *openai.HTTPGateway
	OpenAIEvalKey           string
	SupportRequireTwoFactor bool
	CurlecAccount           string
	CurlecBaseURL           string
	CurlecTestKeyID         string
	CurlecTestKeySecret     string
	CurlecTestWebhookSecret string
	Curlec                  curlec.Gateway
	CurlecLiveKeyID         string
	CurlecLiveKeySecret     string
	CurlecLiveWebhookSecret string
	CurlecLive              curlec.Gateway

	ChannexBaseURL       string
	ChannexAPIKey        string
	ChannexGroupID       string
	ChannexWebhookSecret string
	Channex              channex.Gateway

	TTLockBaseURL      string
	TTLockClientID     string
	TTLockClientSecret string
	TTLock             ttlock.Gateway
}

func New(env *config.Env, app *laravel.App) Services {
	baseURL := env.String("CURLEC_BASE_URL", "https://api.razorpay.com")
	keyID := strings.TrimSpace(env.String("CURLEC_TEST_KEY_ID", ""))
	keySecret := strings.TrimSpace(env.String("CURLEC_TEST_KEY_SECRET", ""))
	webhookSecret := strings.TrimSpace(env.String("CURLEC_TEST_WEBHOOK_SECRET", ""))
	liveKey := strings.TrimSpace(env.String("CURLEC_LIVE_KEY_ID", ""))
	liveSecret := strings.TrimSpace(env.String("CURLEC_LIVE_KEY_SECRET", ""))

	chBaseURL := env.String("CHANNEX_BASE_URL", "https://staging.channex.io/api/v1")
	chAPIKey := strings.TrimSpace(env.String("CHANNEX_API_KEY", ""))
	chGroupID := strings.TrimSpace(env.String("CHANNEX_GROUP_ID", ""))
	chWebhookSecret := strings.TrimSpace(env.String("CHANNEX_WEBHOOK_SECRET", ""))

	ttBaseURL := env.String("TTLOCK_BASE_URL", "https://euapi.ttlock.com")
	ttClientID := strings.TrimSpace(env.String("TTLOCK_CLIENT_ID", ""))
	ttClientSecret := strings.TrimSpace(env.String("TTLOCK_CLIENT_SECRET", ""))

	svc := Services{
		SendOutgoingWebhook:     outgoingwebhooks.Send,
		Bukku:                   buildBukku(env),
		MyInvois:                buildMyInvois(env),
		OpenAI:                  buildOpenAI(env),
		OpenAIEvalKey:           strings.TrimSpace(env.String("AI_EVAL_OPENAI_KEY", "")),
		SupportRequireTwoFactor: env.Bool("SUPPORT_REQUIRE_2FA", false),
		CurlecAccount:           env.String("CURLEC_ACCOUNT", "primary"),
		CurlecBaseURL:           baseURL,
		CurlecTestKeyID:         keyID,
		CurlecTestKeySecret:     keySecret,
		CurlecTestWebhookSecret: webhookSecret,
		Curlec:                  curlec.NewHTTPGateway(baseURL, keyID, keySecret),
		CurlecLiveKeyID:         liveKey, CurlecLiveKeySecret: liveSecret,
		CurlecLiveWebhookSecret: strings.TrimSpace(env.String("CURLEC_LIVE_WEBHOOK_SECRET", "")),
		CurlecLive:              curlec.NewHTTPGateway(baseURL, liveKey, liveSecret),

		ChannexBaseURL:       chBaseURL,
		ChannexAPIKey:        chAPIKey,
		ChannexGroupID:       chGroupID,
		ChannexWebhookSecret: chWebhookSecret,
		Channex:              channex.NewHTTPGateway(chBaseURL, chAPIKey),

		TTLockBaseURL:      ttBaseURL,
		TTLockClientID:     ttClientID,
		TTLockClientSecret: ttClientSecret,
		TTLock:             ttlock.NewHTTPGateway(ttBaseURL, ttClientID, ttClientSecret),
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
		if !svc.TTLockConfigured() {
			ttlockWarnOnce.Do(func() {
				slog.Warn("Door locks are off: TTLock keys are not set.")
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

func (s *Services) TTLockConfigured() bool {
	return s != nil &&
		strings.TrimSpace(s.TTLockClientID) != "" &&
		strings.TrimSpace(s.TTLockClientSecret) != "" &&
		s.TTLock != nil
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

func (s *Services) CurlecFor(mode models.GatewayMode) (curlec.Gateway, string, string) {
	if s == nil {
		return nil, "", ""
	}
	switch mode {
	case models.GatewayLive:
		if s.CurlecLiveKeyID != "" && s.CurlecLiveKeySecret != "" && s.CurlecLiveWebhookSecret != "" {
			return s.CurlecLive, s.CurlecLiveKeyID, s.CurlecLiveWebhookSecret
		}
	case models.GatewayTest:
		if s.CurlecConfigured() {
			return s.Curlec, s.CurlecTestKeyID, s.CurlecTestWebhookSecret
		}
	}
	return nil, "", ""
}
