package services

import (
	"app/integrations/openai"

	"go.laravel.com/config"
)

func buildOpenAI(env *config.Env) openai.Gateway {
	return openai.NewHTTPGateway(
		env.String("OPENAI_URL", openai.DefaultBaseURL),
		env.String("OPENAI_TEXT_MODEL", openai.DefaultModel),
		env.Bool("OPENAI_STORE", false),
	)
}
