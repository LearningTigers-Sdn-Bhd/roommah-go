# eLock locks and Keyport server contract

**Scope:** Port (`eLock locks`, `Keyport (eLock card encoder agent)` — server half only per Decision 106)
**Status:** Done

## Source in Estatell

Paths are relative to `../estatell/estatell/` (plus `../estatell-keyport/` for the wire contract only; the agent itself is not ported).

- Docs: `docs/27-door-locks/01-ttlock-integration.md`, `docs/27-door-locks/02-keyport.md`, `../estatell-keyport/docs/ESTATELL_CONTRACT.md`
- Code (read for behaviour only):
  - `app/Actions/DoorLocks/AddElockLock.php`, `UpdateElockLock.php`, `RemoveElockLock.php`
  - `app/Actions/DoorLocks/CreateKeyportPairingCode.php`, `PairKeyportDevice.php`, `RevokeKeyportDevice.php`
  - `app/Actions/DoorLocks/CreateKeyportJob.php`, `ClaimKeyportJob.php`, `ReportKeyportJobResult.php`, `CancelKeyportJob.php`, `SweepKeyportJobs.php`, `RecordKeyportHeartbeat.php`, `QueueStayKeyCards.php`
  - `app/Http/Controllers/DoorLocks/KeyportDeviceController.php`, `KeyportJobController.php`, `KeyportSettingsController.php`, `app/Http/Controllers/Reservations/ReservationKeyCardController.php`
  - `app/Services/Keyport/UnitKeyCards.php`
- Tests (the expected results):
  - `tests/Feature/DoorLocks/KeyportPairingTest.php`
  - `tests/Feature/DoorLocks/KeyportJobsTest.php`
  - `tests/Feature/DoorLocks/KeyportCardsTest.php`
  - `tests/Feature/DoorLocks/KeyportSettingsTest.php`

## What changes for short-term rentals

- Uses Roommah's domain term **unit** (`unit_id`) instead of Estatell's room (`room_id`), and attaches card jobs to `stays` (`stay_id`) instead of `reservation_units`.
- Agent bearer authentication reuses Roommah's `api_tokens` table, `actions/access/apitokens`, and `guards.RequireAPIToken` with a dedicated `keyport:agent` ability (Decision 108). Tokens use the `rmh_live_` prefix and store only SHA-256 digests.
- Keyport device reader states and job payload/result fields are stored in relational columns (`keyport_device_readers` and typed columns on `keyport_jobs`) rather than `jsonb` (Decision 109).
- Per-property provider switches (`ttlock` and `elock`) live on `property_settings` behind the existing boolean `features.DoorLocks` flag (Decision 109).
- Operations staff (`reservations.manage`) request stay key cards, matching Decision 23.
- Server half only (Decision 106): no front-desk Keyport agent binary or React hardware UI is ported in this change.

## Behaviour

1. **Provider gating**: Platform admins enable `door-locks` for a property and can toggle TTLock and eLock individually via `PUT /admin/properties/{code}/door-lock-providers` (at least one provider must stay enabled). When a provider is off, its staff routes return `404`, its check-in hooks do nothing, and the Keyport agent API returns `403 door_locks_disabled`.
2. **eLock lock management (`locks.manage`)**:
   - Add an eLock lock by name, RF57 lock number (`building.floor.room[.subroom]`), and optional unit link. Refuses duplicate lock numbers at the property, units belonging to another property, archived units, or units already linked to another lock.
   - Edit an eLock lock's name, lock number, or unit link. Refuses TTLock locks, duplicate numbers, and unavailable/foreign units. Previously written cards keep their historical lock number.
   - Remove an eLock lock. Refuses TTLock locks, locks with a pending or claimed job, or locks where a checked-in stay still holds an unerased card. Finished jobs keep their history (`door_lock_id` becomes `NULL`).
3. **Keyport PC pairing and lifecycle**:
   - Staff (`locks.manage`) generate a single-use 8-character pairing code (`XXXX-XXXX`, 10-minute expiry). Only its SHA-256 hash is saved; plaintext is flashed once in encrypted session flash.
   - An agent calls `POST /api/keyport/v1/pair` (header `X-Keyport-Version: 1`, throttled 10/min per IP). Canonicalizes lower-case/space/dash variants, verifies code exists (`404 invalid_pairing_code`), unused (`409 pairing_code_used`), unexpired (`410 pairing_code_expired`), and property allows eLock (`403 door_locks_disabled`). Atomically issues a `keyport:agent` API token, creates `keyport_devices`, marks the code used, and returns `{device_id, device_token, property_code, property_name, poll_seconds}` once.
   - Staff (`locks.manage`) revoke a paired PC (`revoked_at` + API token revoked atomically) or delete an already-revoked PC (refuses live PCs; keeps past job rows with `device_id = NULL`).
   - An agent calls `POST /api/keyport/v1/unpair` to revoke itself (`204`).
4. **Stay key card jobs**:
   - On check-in to a unit with an eLock lock, if eLock is allowed and the property has at least one non-revoked Keyport device, Roommah queues one `guest_card.issue` job with idempotency key `checkin:{stay_id}:{lock_id}`. TTLock sync never touches eLock locks, and eLock check-in never touches TTLock locks.
   - Staff (`reservations.manage`) create `guest_card.issue`, `guest_card.rewrite`, or `guest_card.erase` jobs on a stay (`POST /p/{code}/stays/{stay}/key-cards`). `guest_card.read` is rejected on the stay route.
   - Rules: lock must be eLock on this property; lock must be on the stay's current unit except `erase` may target a previous lock where this stay has a succeeded card serial; `issue` and `rewrite` require `stay.status == checked_in` and a future departure time in the property's time zone; `rewrite` and `erase` require a previous succeeded `issue`/`rewrite` serial on that stay+lock; a second pending or claimed job on the same stay+lock is refused; an explicit idempotency `key` returns the same job if `(property, stay, lock, type)` match or refuses if reused elsewhere.
   - Staff cancel a pending job (`POST .../jobs/{job}/cancel`); once claimed, cancel returns a refusal because v1 has no push cancel.
5. **Agent claim and result endpoints**:
   - `POST /api/keyport/v1/jobs/claim` validates the health payload first (invalid values return `422 invalid_request` without recording a heartbeat), records device heartbeat + reader states, sweeps expired pending jobs and lapsed claimed leases for the property, returns `204` if `busy: true`, and otherwise claims the oldest unexpired pending job for the device's property with `FOR UPDATE SKIP LOCKED` and a 120-second lease. Supports `Idempotency-Key` replay via `guards.IdempotentAPIWrite` and immediate response when `long_poll: false` (or `poll_seconds == 0`).
   - `POST /api/keyport/v1/jobs/{job}/result` saves the agent's reported result (`succeeded`, `failed`, `uncertain`, `cancelled`, `expired`) for a job owned by that device (`404 job_not_found` otherwise). Repeating the exact same `(status, serial, error_code)` returns `204`; a different result on a finished job returns `409 job_already_finished`.

## Rules

- **RF57 lock number**: `^(\d{1,3})\.(\d{1,3})\.(\d{1,6})(?:\.(\d{1,3}))?$` with building `1..255`, floor `1..255`, room `0..999999`, optional subroom `0..127`.
- **Job types**: only `guest_card.issue`, `guest_card.rewrite`, `guest_card.erase`, `guest_card.read`. Special/master cards do not exist in the enum.
- **Flags**: check-in-time flag (`128`) is refused until a start-time issuer exists.
- **Timers**: pairing code lifetime = 10 minutes; job expiry = 10 minutes; claim lease = 120 seconds; device online window = 60 seconds; default `poll_seconds` = 25 (`0` in test env).
- **Lease lapse**: claimed write (`issue`, `rewrite`, `erase`) past `lease_until` transitions to `uncertain` (`error_code = 'lease_expired'`) and is never offered again. Claimed `read` past `lease_until` transitions to `failed` (`error_code = 'lease_expired'`). Pending job past `expires_at` transitions to `expired` (`error_code = 'job_expired'`).
- **Timestamps on the wire**: `created_at`, `expires_at`, `payload.check_in`, `payload.check_out` are property-local `YYYY-MM-DD HH:MM:SS` with no offset.
- **Protocol version**: `X-Keyport-Version` header must parse as integer `>= 1`, otherwise `426 upgrade_required`.
- **Cross-property isolation**: property always comes from the authenticated device token, never the request body; staff routes return `404` for another property's lock, device, job, or stay.

## Data

- `door_locks`: adds `provider` (`'ttlock' | 'elock'`, default `'ttlock'`), makes `ttlock_lock_id` nullable, adds `lock_no varchar(40)`, replaces unique index with partial unique indexes per provider, adds shape check constraint.
- `api_tokens`: extends ability check constraint to `('ai:chat', 'kiosk:*', 'keyport:agent')`.
- `property_settings`: adds `door_lock_ttlock_enabled` and `door_lock_elock_enabled` (both default `true`, check at least one `true`).
- `keyport_devices`: property-scoped, references `(property_id, api_token_id)` -> `api_tokens(property_id, id)`.
- `keyport_device_readers`: relational reader states per device (`kind`, `state`).
- `keyport_pairing_codes`: property-scoped, stores `code_hash` (SHA-256 unique), `expires_at`, `used_at`, `device_id`.
- `keyport_jobs`: property-scoped, stores typed payload and result columns, `public_id` (`job_...`), `idempotency_key` (unique), lease/expiry timestamps.

## Pages and routes

- Keyport Agent API:
  - `POST /api/keyport/v1/pair`
  - `POST /api/keyport/v1/unpair`
  - `POST /api/keyport/v1/jobs/claim`
  - `POST /api/keyport/v1/jobs/{job}/result`
- Staff Door Locks / Keyport routes (under `/p/{code}`):
  - `GET /settings/door-locks` (extended with `providers` and `keyport` props)
  - `POST /settings/door-locks/elocks`, `PUT /settings/door-locks/elocks/{lock}`, `DELETE /settings/door-locks/elocks/{lock}`
  - `POST /settings/door-locks/keyport/pairing-codes`
  - `POST /settings/door-locks/keyport/devices/{device}/revoke`, `DELETE /settings/door-locks/keyport/devices/{device}`
  - `POST /settings/door-locks/keyport/jobs/{job}/cancel`
  - `POST /stays/{stay}/key-cards`, `POST /stays/{stay}/key-cards/{job}/cancel`
  - `GET /stays/{stay}` (extended with `keyCards` and `lockProviders` props)
- Admin route:
  - `PUT /admin/properties/{code}/door-lock-providers`

## Tests

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `tests/feature/doorlocks/keyport_pairing_test.go` | `KeyportPairingTest.php` | Pairing code hash, canonical variants, single-use 409, expiry 410, invalid 404, version 426, validation 422, unpair revokes API token |
| `tests/feature/doorlocks/keyport_jobs_test.go` | `KeyportJobsTest.php` | Missing/wrong/revoked token 401, feature/provider off 403, heartbeat & readers, property-local claim & lease, `long_poll: false` & invalid 422, `Idempotency-Key` claim replay & conflict, single-device claim & busy skip, cross-property isolation, expiry & lease sweep (`uncertain` vs `failed`), idempotent result & 409 conflict & unknown/foreign 404 |
| `tests/feature/doorlocks/keyport_cards_test.go` | `KeyportCardsTest.php` | Add/update/remove eLock lock validation & guards, TTLock isolation from eLock, check-in auto-queueing, rewrite/erase serial rules, room-move previous-lock erase only, stale checkout detection, cancel pending vs claimed |
| `tests/feature/doorlocks/keyport_settings_test.go` | `KeyportSettingsTest.php` | Staff permissions, pairing code flash, device revoke/remove, eLock lock CRUD & cross-property 404, pagination & search, stay key-card endpoint, per-provider gating (`ttlock`-only vs `elock`-only) |

## Open questions

None.
