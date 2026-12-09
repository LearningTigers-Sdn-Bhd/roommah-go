package apiaccess_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/actions/access/apitokens"
	"app/actions/core"
	"app/guards"
	"app/models"
	"app/tests"
)

func newAPIClient(t *testing.T) *laraveltest.Client {
	t.Helper()
	return tests.New(t, laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		api := options.Routes.API
		options.Routes.API = func(route *routing.Router, cfg *config.Config) {
			api(route, cfg)
			ai := guards.RequireAPIToken{Ability: models.APIAbilityAIChat}
			kiosk := guards.RequireAPIToken{Ability: "kiosk:lookup"}
			route.Get("/token-probe/{code}/ai", authProbe).Middleware(ai)
			route.Get("/token-probe/{code}/kiosk", authProbe).Middleware(kiosk)
			route.Get("/token-probe/current", authProbe).Middleware(ai)
			route.Middleware(ai, guards.IdempotentAPIWrite{}).Group(func(route *routing.Router) {
				route.Post("/token-probe/{code}/write/{target}", writeProbe)
				route.Put("/token-probe/{code}/write/{target}", writeProbe)
			})
		}
	}))
}

func authProbe(r *web.Request) *web.Response {
	return web.JSON(map[string]any{
		"property_id": guards.CurrentAPIToken(r).PropertyID,
		"has_staff":   auth.ID(r) != "",
	})
}

func writeProbe(r *web.Request) *web.Response {
	token := guards.CurrentAPIToken(r)
	if r.PathValue("target") == "refuse" {
		return web.JSON(map[string]string{"error": "refused"}).WithStatus(http.StatusUnprocessableEntity)
	}
	if err := core.LogActivity(r, &token.PropertyID, nil, "api_probe.written", "api_token", token.ID, nil); err != nil {
		return web.Fail(err)
	}
	switch r.PathValue("target") {
	case "fail":
		return web.JSON(map[string]string{"error": "failed"}).WithStatus(http.StatusInternalServerError)
	case "unsupported":
		return web.Text("Not a JSON reply")
	case "no-content":
		return web.NoContent()
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return web.Fail(err)
	}
	return web.Created(map[string]string{"body": string(body)})
}

func issueToken(t *testing.T, ctx context.Context, propertyID int64, ability models.APIAbility) string {
	t.Helper()
	token, err := apitokens.Issue(ctx, propertyID, nil, "Test integration", ability)
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func execute(t *testing.T, ctx context.Context, query string, args ...any) {
	t.Helper()
	if _, err := db.Exec(ctx, query, args...); err != nil {
		t.Fatal(err)
	}
}
