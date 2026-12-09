package guards

import (
	"context"
	"net/http"
	"time"

	"go.laravel.com"
	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/web"
)

// WithChatAPIReplay keeps the lock across the reply's short transactions.
// The caller saves a successful buffered response during turn finalization.
func WithChatAPIReplay(r *web.Request, answer func(func(context.Context, *web.Response) error) *web.Response) *web.Response {
	key, failure := readAPIWriteKey(r)
	if failure != nil {
		return failure
	}
	if key == nil {
		return answer(nil)
	}
	lock := cache.Lock(key.lockName(), 2*time.Minute)
	acquired, err := lock.Acquire(r)
	if err != nil {
		return web.Fail(err)
	}
	if !acquired {
		return apiAccessError(http.StatusConflict, "idempotency_busy", "This message is being answered. Wait a moment and retry with the same Idempotency-Key.")
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(r), 5*time.Second)
		defer cancel()
		if _, err := lock.Release(ctx); err != nil {
			laravel.Report(ctx, err)
		}
	}()
	stored, err := key.find(r)
	if err == nil {
		return stored.replay(key.requestDigest)
	}
	if !db.IsNotFound(err) {
		return web.Fail(err)
	}
	return answer(key.store)
}
