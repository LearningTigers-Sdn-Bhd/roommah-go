package services

import (
	"go.laravel.com/config"

	"app/integrations/myinvois"
)

func buildMyInvois(env *config.Env) myinvois.Gateway {
	return myinvois.NewHTTPGateway(env.String("MYINVOIS_LIVE_URL", ""), env.String("MYINVOIS_SANDBOX_URL", ""))
}
