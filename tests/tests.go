package tests

import (
	"sync"
	"testing"

	"go.laravel.com/cookie"
	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/actions/access"
	"app/bootstrap"
	"app/models"
)

// parallel remembers tests already marked parallel, because a test may build several clients.
var parallel sync.Map

// New builds a test client. Every test runs in parallel: each one works inside its
// own rolled-back transaction, so tests in one package cannot see each other's rows.
func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	if test, ok := t.(*testing.T); ok {
		if _, marked := parallel.LoadOrStore(test, true); !marked {
			test.Parallel()
			test.Cleanup(func() { parallel.Delete(test) })
		}
	}
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":              "testing",
			"APP_DEBUG":            "true",
			"BCRYPT_ROUNDS":        "4",
			"BROADCAST_CONNECTION": "discard",
			"CACHE_STORE":          "memory",
			"FEATURE_STORE":        "memory",
			"INERTIA_SSR":          "false",
			"MAIL_MAILER":          "log",
			"OTEL_SDK_DISABLED":    "true",
			"QUEUE_CONNECTION":     "sync",
			"SEARCH_ENGINE":        "database",
			"SESSION_DRIVER":       "memory",
			"SMS_SENDER":           "log",
			"WORKFLOW_STORE":       "memory",
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}

func TrustBrowser(t testing.TB, client *laraveltest.Client, user models.User) string {
	t.Helper()

	token, err := access.GenerateDeviceToken()
	if err != nil {
		t.Fatal(err)
	}

	now := date.Now(client.Context())
	_, err = db.Exec(client.Context(), `
		insert into user_trusted_devices (user_id, token_hash, device_name, last_used_at, expires_at, created_at, updated_at)
		values (?, ?, 'Test Browser', ?, ?, ?, ?)
	`, user.ID, access.HashDeviceToken(token), now, now.Add(access.TrustedDeviceLifetime), now, now)
	if err != nil {
		t.Fatal(err)
	}

	encrypter, err := crypt.From(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.SetCookie(access.TrustedDeviceCookie, cookie.Encrypt(encrypter, access.TrustedDeviceCookie, token))

	return token
}
