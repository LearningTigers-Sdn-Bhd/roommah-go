package services

import (
	"go.laravel.com/config"

	"app/integrations/bukku"
)

func buildBukku(env *config.Env) bukku.Gateway {
	return bukku.NewHTTPGateway(env.String("BUKKU_LIVE_URL", ""), env.String("BUKKU_SANDBOX_URL", ""))
}
