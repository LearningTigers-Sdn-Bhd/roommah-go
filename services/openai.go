package services

import (
	"app/integrations/openai"

	"go.laravel.com/config"
)

func buildOpenAI(env *config.Env) *openai.HTTPGateway {
	return openai.NewHTTPGateway(env.String("OPENAI_TEXT_MODEL", openai.DefaultModel))
}
