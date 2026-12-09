package guards

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/web"
)

const apiReplayLifetime = 24 * time.Hour

var errRollbackAPIWrite = errors.New("rollback API write")

type IdempotentAPIWrite struct{}

func (IdempotentAPIWrite) Handle(r *web.Request, next web.Next) *web.Response {
	key, failure := readAPIWriteKey(r)
	if failure != nil {
		return failure
	}
	if key == nil {
		return next(r)
	}
	return replayAPIWrite(r, next, *key)
}

func readAPIWriteKey(r *web.Request) (*apiWriteKey, *web.Response) {
	token := CurrentAPIToken(r)
	if token == nil {
		return nil, apiAccessError(http.StatusUnauthorized, "unauthorized", "This API token is not valid.")
	}
	keys := r.Header.Values("Idempotency-Key")
	if len(keys) == 0 {
		return nil, nil
	}
	if len(keys) != 1 || !validAPIWriteKey(keys[0]) {
		return nil, apiAccessError(http.StatusBadRequest, "invalid_idempotency_key", "Send one Idempotency-Key of 1 to 100 visible ASCII characters.")
	}
	contentType := r.Header.Get("Content-Type")
	if mediaType, _, _ := mime.ParseMediaType(contentType); strings.HasPrefix(mediaType, "multipart/") {
		return nil, apiAccessError(http.StatusUnsupportedMediaType, "unsupported_media_type", "Idempotent API writes do not accept multipart bodies.")
	}
	var body []byte
	if r.Body != nil {
		var err error
		body, err = io.ReadAll(r.Body)
		if err != nil {
			return nil, web.Fail(err)
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
	}
	digest := sha256.New()
	io.WriteString(digest, contentType+"\x00"+r.URL.RawQuery+"\x00")
	digest.Write(body)
	scope := apiWriteKey{
		propertyID: token.PropertyID, tokenID: token.ID, method: r.Method,
		pathDigest: fmt.Sprintf("%x", sha256.Sum256([]byte(r.URL.EscapedPath()))),
		key:        keys[0], requestDigest: fmt.Sprintf("%x", digest.Sum(nil)),
	}
	return &scope, nil
}

func validAPIWriteKey(key string) bool {
	if len(key) == 0 || len(key) > 100 {
		return false
	}
	for _, c := range key {
		if c < '!' || c > '~' {
			return false
		}
	}
	return true
}

func replayAPIWrite(r *web.Request, next web.Next, key apiWriteKey) *web.Response {
	var response *web.Response
	err := db.Transaction(r, func(ctx context.Context) error {
		stored, err := key.lockAndFind(ctx)
		if err == nil {
			response = stored.replay(key.requestDigest)
			return nil
		}
		if !db.IsNotFound(err) {
			return err
		}

		response = next(r.WithContext(ctx))
		if response.Status >= http.StatusInternalServerError {
			return errRollbackAPIWrite
		}
		if !canReplayAPIResponse(response) {
			if response.Status >= http.StatusBadRequest {
				return errRollbackAPIWrite
			}
			return errors.New("idempotent API write must return buffered JSON or HTTP 204")
		}
		return key.store(ctx, response)
	})
	if err != nil && !errors.Is(err, errRollbackAPIWrite) {
		return web.Fail(err)
	}
	return response
}

func canReplayAPIResponse(response *web.Response) bool {
	if response.Status == http.StatusNoContent {
		return true
	}
	mediaType, _, _ := mime.ParseMediaType(response.Header.Get("Content-Type"))
	return len(response.Body) > 0 && (mediaType == "application/json" || strings.HasSuffix(mediaType, "+json"))
}

type apiWriteKey struct {
	propertyID, tokenID                    int64
	method, pathDigest, key, requestDigest string
}

type apiWriteResponse struct {
	RequestDigest string
	Status        int
	ContentType   string
	Body          []byte
}

func (key apiWriteKey) lockAndFind(ctx context.Context) (apiWriteResponse, error) {
	lock := key.lockName()
	if _, err := db.Exec(ctx, "select pg_advisory_xact_lock(hashtextextended(?, 0))", lock); err != nil {
		return apiWriteResponse{}, fmt.Errorf("lock API write: %w", err)
	}
	return key.find(ctx)
}

func (key apiWriteKey) lockName() string {
	return fmt.Sprintf("api-write:%d:%d:%s:%s:%s", key.propertyID, key.tokenID, key.method, key.pathDigest, key.key)
}

func (key apiWriteKey) find(ctx context.Context) (apiWriteResponse, error) {
	return db.SelectOne[apiWriteResponse](ctx, `
		select request_digest, status, content_type, body from api_idempotency_keys
		where property_id = ? and api_token_id = ? and method = ? and path_digest = ? and idempotency_key = ? and expires_at > ?
	`, key.propertyID, key.tokenID, key.method, key.pathDigest, key.key, date.Now(ctx))
}

func (key apiWriteKey) store(ctx context.Context, response *web.Response) error {
	body := response.Body
	if body == nil {
		body = []byte{}
	}
	_, err := db.Exec(ctx, `
		insert into api_idempotency_keys (property_id, api_token_id, method, path_digest, idempotency_key,
			request_digest, status, content_type, body, expires_at)
		values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		on conflict (property_id, api_token_id, method, path_digest, idempotency_key) do update
		set request_digest = excluded.request_digest, status = excluded.status, content_type = excluded.content_type,
			body = excluded.body, expires_at = excluded.expires_at
	`, key.propertyID, key.tokenID, key.method, key.pathDigest, key.key, key.requestDigest,
		response.Status, response.Header.Get("Content-Type"), body, date.Now(ctx).Add(apiReplayLifetime))
	if err != nil {
		return fmt.Errorf("store API write response: %w", err)
	}
	return nil
}

func (stored apiWriteResponse) replay(digest string) *web.Response {
	if stored.RequestDigest != digest {
		return apiAccessError(http.StatusConflict, "idempotency_conflict", "This Idempotency-Key was already used with different request input. Send the original input or use a new key.")
	}
	response := &web.Response{Status: stored.Status, Body: stored.Body, Header: make(http.Header)}
	if stored.ContentType != "" {
		response.WithHeader("Content-Type", stored.ContentType)
	}
	return response.WithHeader("Idempotent-Replayed", "true")
}
