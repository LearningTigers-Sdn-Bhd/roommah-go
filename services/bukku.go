package services

import (
	"log/slog"
	"sync"

	"go.laravel.com/config"

	"app/integrations/bukku"
)

var bukkuWarnOnce sync.Once

func buildBukku(env *config.Env) bukku.Gateway {
	gateway := bukku.NewHTTPGateway(env.String("BUKKU_LIVE_URL", ""), env.String("BUKKU_SANDBOX_URL", ""))
	if env.String("APP_ENV", "") != "testing" && !gateway.Available(true) && !gateway.Available(false) {
		bukkuWarnOnce.Do(func() { slog.Warn("Accounting is off: Bukku API URLs are missing.") })
	}
	return gateway
}
