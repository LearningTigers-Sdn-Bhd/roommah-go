package guards

import (
	"time"

	"go.laravel.com/rate"
	"go.laravel.com/web"
)

func LimitAIChat(r *web.Request, key string, limit int, window time.Duration) *web.Response {
	if _, err := rate.Attempt(r, key, rate.Per(limit, window)); err != nil {
		return apiTokenRateError(err)
	}
	return nil
}
