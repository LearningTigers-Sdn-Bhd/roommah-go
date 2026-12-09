# API tokens and write retries

**Scope:** Port (API tokens), Core (idempotency keys for API writes)
**Status:** Done

## Source in Estatell

- Docs: `docs/28-api-access/01-api-tokens.md`.
- Code: `app/Http/Middleware/AuthenticateApiToken.php`, `app/Http/Middleware/ReplayIdempotentRequest.php`, `app/Actions/ApiAccess/StoreIdempotentResponse.php`, and `app/Actions/ApiAccess/PruneIdempotencyKeys.php`.
- Tests: `tests/Feature/ApiAccess/KioskTokenAuthTest.php`, `tests/Feature/ApiAccess/BookingClientIdempotencyTest.php`, and `tests/Feature/AiAssistant/AiChatApiTest.php`.

## What changes for short-term rentals

Roommah issues property-owned tokens through staff settings and stores their digests in PostgreSQL. Laravel for Go provides request middleware. Roommah keeps its existing booking-client credentials and routes. Kiosk pairing and endpoints and AI routes have their own tasks.

## Behaviour

1. Verified staff with the property settings permission can list, create and revoke the property's kiosk tokens. Support sessions cannot access token management. Creation and revocation record the staff actor in the property activity log.
2. Create a named token with one explicit ability. The settings page shows the opaque bearer secret once. The redirect carries it in encrypted, property-specific session flash. A staff member can revoke a token immediately and see its revocation in the list.
3. Each bearer route declares its required ability. The guard supplies the authenticated token and property ID in the request context. If the route has a `{code}` property parameter, it must match that property. Missing, invalid, expired, revoked or wrong-ability credentials and suspended properties return a JSON `401 unauthorized`.
4. Successful authentication and rejected authentication have separate limits of 120 requests per minute, keyed by token and IP respectively. A throttled request returns `429 rate_limited` with `Retry-After`.
5. Token-authenticated JSON write routes can opt into idempotency after authentication. Send `Idempotency-Key` with 1–100 visible ASCII characters. A missing header runs normally. An invalid header returns `400 invalid_idempotency_key`.
6. Within 24 hours, the same token, HTTP method and request path with the same key and request fingerprint replay the original status and body with `Idempotent-Replayed: true`. Different input on the same key returns `409 idempotency_conflict`. The fingerprint covers the raw request body, query and content type. Keys can be reused after expiry.

## Rules

- Staff settings issue `kiosk:*` tokens, which cover kiosk abilities. Platform admins issue `ai:chat` tokens through Chat API connections. There is no global wildcard. Bearer auth never uses or creates a staff session.
- Roommah generates tokens with 32 cryptographically random bytes and an `rmh_live_` prefix. Only SHA-256 digests are stored. Staff-issued tokens remain valid until revoked. The guard also honors any expiry set by an issuing integration.
- The idempotency middleware stores buffered JSON responses below HTTP 500 and empty HTTP 204 responses. Keyed multipart input returns `415`. A server failure or unsupported response rolls back the write. A PostgreSQL transaction lock serializes calls with the same key, so the operation and stored response commit together. Handlers pass the request context to database operations and defer external effects until commit. The replay contains the status, content type and body. The scheduler prunes expired responses daily.
- The Chat API is an exception to the transaction wrapper (Decision 102). It acquires a cache lock for the same property, token, method, path and key, then checks for replay before running the assistant. An overlapping request can return `409 idempotency_busy`. The reply uses short transactions and writes its replay alongside the completed turn. Both wrappers share the request digest, 24-hour expiry and response format.

## Data

- `api_tokens` stores property, name, ability, digest, timestamps, and optional expiry and revocation times.
- `api_idempotency_keys` stores property and token IDs, method, path digest, key, request digest, response status, content type, body and expiry. The key is a column with a unique constraint in its token and route scope. The response body is stored as bytes.

## Pages and routes

- `GET` and `POST /p/{code}/settings/api-tokens` list and issue credentials. `DELETE /p/{code}/settings/api-tokens/{token}` revokes one.
- `guards.RequireAPIToken` protects integration routes. `guards.CurrentAPIToken` supplies the token and its property ID. Apply `guards.IdempotentAPIWrite` after authentication on JSON writes that support retries.

## Tests

| Roommah behaviour | Estatell test | Case |
| --- | --- | --- |
| Token lifecycle and bearer authentication | `KioskTokenAuthTest.php`, `AiChatApiTest.php` | One-time disclosure, property and ability limits, session isolation, expiry and revocation |
| API write retries | `BookingClientIdempotencyTest.php`, `AiChatApiTest.php` | Replay, independent callers and paths, refusals, payload conflict, expiry and concurrent retries |

## Open questions

None.
