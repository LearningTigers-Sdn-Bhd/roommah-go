package platform_test

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"testing"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/tests"
)

// redisClient boots the app on the production store layout: cache on Redis with
// Postgres as failover, encrypted sessions on Redis. CI sets REDIS_TESTS=1 so a
// missing Redis fails there instead of skipping.
func redisClient(t *testing.T) *laraveltest.Client {
	t.Helper()
	if conn, err := net.DialTimeout("tcp", "127.0.0.1:6379", time.Second); err != nil {
		if os.Getenv("REDIS_TESTS") != "" {
			t.Fatalf("REDIS_TESTS is set but Redis is unreachable: %v", err)
		}
		t.Skip("Redis is not running on 127.0.0.1:6379")
	} else {
		conn.Close()
	}
	return tests.New(t, laraveltest.Env(map[string]string{
		"REDIS_URL":             "redis://127.0.0.1:6379",
		"CACHE_STORE":           "failover",
		"CACHE_FAILOVER_STORES": "redis,database",
		"CACHE_PREFIX":          fmt.Sprintf("test_%d_", time.Now().UnixNano()),
		"SESSION_DRIVER":        "redis",
		"SESSION_ENCRYPT":       "true",
	}))
}

func TestCacheAndRateLimitsUseRedis(t *testing.T) {
	client := redisClient(t)
	ctx := client.Context()
	if err := cache.Put(ctx, "probe", "ok", time.Minute); err != nil {
		t.Fatal(err)
	}
	if value, found, err := cache.Get[string](ctx, "probe"); err != nil || !found || value != "ok" {
		t.Fatalf("cache round trip failed: %q %v %v", value, found, err)
	}
	for range 5 {
		client.From("/register").Post("/register", nil).AssertInvalid("email")
	}
	client.Post("/register", nil).AssertStatus(429)
	// The failover store writes Postgres only when Redis fails.
	client.AssertDatabaseEmpty("cache")
}

func TestSessionsUseRedis(t *testing.T) {
	client := redisClient(t)
	mailtest.New(client)
	prop := client.Create(factories.Property)
	staff := client.Create(factories.OwnerOf(prop))
	client.Post("/login", url.Values{"email": {staff.Email}, "password": {"password"}}).
		AssertRedirect("/login/verify-device").AssertGuest()
	// The pending sign-in lives in the session, so this page only renders if the session was read back.
	client.Get("/login/verify-device").AssertOK()
	client.AssertDatabaseEmpty("sessions")
}
