package services

import (
	"log/slog"
	"sync"

	"go.laravel.com/config"

	"app/integrations/myinvois"
)

var myInvoisWarnOnce sync.Once

func buildMyInvois(env *config.Env) myinvois.Gateway {
	gateway := myinvois.NewHTTPGateway(env.String("MYINVOIS_LIVE_URL", ""), env.String("MYINVOIS_SANDBOX_URL", ""))
	if env.String("APP_ENV", "") != "testing" && !gateway.Available(true) && !gateway.Available(false) {
		myInvoisWarnOnce.Do(func() { slog.Warn("E-invoicing is off: MyInvois API URLs are missing.") })
	}
	return gateway
}
