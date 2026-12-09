package guards

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/rate"
	"go.laravel.com/web"

	"app/actions/access/apitokens"
	"app/models"
)

type apiTokenContextKey struct{}

type RequireAPIToken struct {
	Ability          models.APIAbility
	UnauthorizedCode string
}

func (m RequireAPIToken) Handle(r *web.Request, next web.Next) *web.Response {
	limit := rate.PerMinute(120)
	code := strings.ToUpper(r.PathValue("code"))
	token, err := apitokens.Authenticate(r, r.BearerToken(), code)
	if err != nil && !db.IsNotFound(err) {
		return web.Fail(err)
	}
	if token.ID == 0 || !token.Ability.Allows(m.Ability) {
		if _, err := rate.Attempt(r, "api-token:rejections:"+r.IP(), limit); err != nil {
			return apiTokenRateError(err)
		}
		errCode := m.UnauthorizedCode
		if errCode == "" {
			errCode = "unauthorized"
		}
		return apiAccessError(http.StatusUnauthorized, errCode, "This API token is not valid.").
			WithHeader("WWW-Authenticate", "Bearer")
	}
	if _, err := rate.Attempt(r, fmt.Sprintf("api-token:%d", token.ID), limit); err != nil {
		return apiTokenRateError(err)
	}
	ctx := context.WithValue(r, apiTokenContextKey{}, &token)
	return next(r.WithContext(ctx)).WithHeader("Cache-Control", "no-store")
}

func CurrentAPIToken(ctx context.Context) *models.APIToken {
	token, _ := ctx.Value(apiTokenContextKey{}).(*models.APIToken)
	return token
}

func apiTokenRateError(err error) *web.Response {
	if throttle, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
		seconds := max(int(math.Ceil(throttle.RetryAfter.Seconds())), 1)
		return apiAccessError(http.StatusTooManyRequests, "rate_limited", "Too many requests. Wait a moment and try again.").
			WithHeader("Retry-After", strconv.Itoa(seconds))
	}
	return web.Fail(err)
}

func apiAccessError(status int, code, message string) *web.Response {
	return web.JSON(map[string]any{"error": map[string]string{"code": code, "message": message}}).
		WithStatus(status).WithHeader("Cache-Control", "no-store")
}
