# Phase 3b: Channel manager (Channex), door locks (TTLock), and concierge guest app

**Scope:** Core (from [features.md](../features.md) sections 21, 27, 30)
**Status:** Done

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

### Channel manager via Channex (21)
- Docs:
  - `docs/21-channels/01-connections-and-feature-gate.md`
  - `docs/21-channels/02-mappings-and-capability.md`
  - `docs/21-channels/04-ari-sync.md`
  - `docs/21-channels/05-booking-ingestion.md`
  - `docs/21-channels/08-owner-channels-page.md`
  - `docs/21-channels/09-certification.md`
- Code (behaviour reference only): `app/Actions/Channels/`, `app/Services/Channels/`, `app/Jobs/FlushChannelAriJob.php`, `app/Jobs/PullChannelRevisionsJob.php`
- Tests:
  - `tests/Feature/Channels/EnsureChannelManagerIsActiveTest.php`
  - `tests/Feature/Channels/SyncChannelStructureTest.php`
  - `tests/Feature/Channels/SaveChannelMappingTest.php`
  - `tests/Feature/Channels/RecordChannelAriChangeTest.php`
  - `tests/Feature/Channels/FlushChannelAriTest.php`
  - `tests/Feature/Channels/ChannexWebhookTest.php`
  - `tests/Feature/Channels/IngestChannelBookingTest.php`
  - `tests/Feature/Channels/PostOtaCollectedPaymentTest.php`

### Door locks with TTLock (27)
- Docs:
  - `docs/27-door-locks/01-ttlock-integration.md`
- Code (behaviour reference only): `app/Actions/DoorLocks/`, `app/Services/DoorLocks/`, `app/Jobs/SyncStayPasscodesJob.php`, `app/Jobs/ExpireDoorCredentials.php`
- Tests:
  - `tests/Feature/DoorLocks/DoorLockSettingsTest.php`
  - `tests/Feature/DoorLocks/StayPasscodesTest.php`
  - `tests/Feature/DoorLocks/UnitDoorPinsTest.php`
  - `tests/Feature/DoorLocks/TtlockApiTest.php`

### Concierge guest app (30)
- Docs:
  - `docs/30-concierge/01-overview.md`
- Code (behaviour reference only): `app/Actions/Concierge/`, `app/Http/Controllers/Concierge/`
- Tests:
  - `tests/Feature/Concierge/ConciergeStayTest.php`
  - `tests/Feature/Concierge/ConciergeGuideContentTest.php`
  - `tests/Feature/Concierge/ConciergeSettingsTest.php`
  - `tests/Feature/Concierge/ConciergePaymentTest.php`
  - `tests/Feature/Concierge/ConciergeInStayTest.php`
  - `tests/Feature/Concierge/ConciergeCheckOutAskTest.php`
  - `tests/Feature/Concierge/ConciergeEInvoiceTest.php`

## What changes for short-term rentals

- **Self-serve channel management + Airbnb:** Short-term rental hosts and property managers manage their own Channex structure sync, OTA connections (including Airbnb listing mappings), and ARI refresh behind `channels.manage`, gated by the per-property `channel-manager` feature flag. OTA extranet passwords are never stored.
- **No dorm beds or day-use strategies:** Roommah sells whole units and unit types (`per_room` or `per_person` sell modes). Dorm bed strategies and day-use plans stay deferred.
- **Pre-arrival + check-in TTLock passcodes:** STR properties have no front desk, so properties can issue timed passcodes either at check-in or pre-arrival (still valid strictly from check-in time on arrival date to check-out time on departure date in the property time zone). Keyport/eLock card encoders and IC cards stay deferred as **Decide** items.
- **Passcode reveal auditing:** Staff with `locks.view` or `locks.manage` see masked passcodes by default and reveal the code via a logged endpoint so every staff view is audited in `activity_logs` without ever logging the code value.
- **Focused Concierge guest page:** Lives behind the existing signed guest stay link (`guards/guest_link.go`), rate limited, showing only data Roommah holds (stay details, door code, Wi-Fi, house rules, arrival/departure instructions, check-out time, folio balance, and links to pre-check-in/registration card). The optional assistant adds chat and quote checkout through the [AI assistant module](ai-assistant.md). The signed stay page also handles check-in, payment, check-out requests, refund requests and e-invoice requests. The property lobby is the entry point for walk-in bookings.

## Behaviour

### 1. Channel manager (Channex)
1. Platform admin turns on the `channel-manager` feature flag for a property. When off, every property channel route returns `404`.
2. Platform credentials (`CHANNEX_BASE_URL`, `CHANNEX_API_KEY`, `CHANNEX_GROUP_ID`, `CHANNEX_WEBHOOK_SECRET`) come from `.env`. When any is missing, one warning is logged at startup, Settings → Channels shows a warning banner, and outbound actions are disabled with the reason.
3. Staff with `channels.view` open `/p/{code}/settings/channels` to inspect property sync status, connected OTAs (including Airbnb), mappings, alerts, recent ingested bookings, and the certification checklist (`/p/{code}/settings/channels/certification`).
4. Staff with `channels.manage` trigger **Sync structure** (queued `jobs.SyncChannelStructure`), connect an OTA (`BookingCom`, `Agoda`, `Expedia`, `Hostelworld`, `AirBNB`), save room/rate/listing mappings (`channel_ota_mappings`), activate/pause connections, trigger **Full refresh** (queued 500-day ARI push, guarded to once per 24h), retry failed booking revisions, and resolve alerts.
5. Every change to units, unit blocks, daily rates, restrictions, rate plans, or stays records a range in `channel_ari_changes` and queues `jobs.FlushChannelAri`. The job coalesces unsent rows per property, computes live availability (`UnitTypeAvailability`) and rates/restrictions, compresses consecutive equal days into `date_from`/`date_to` spans, and sends at most 1 `POST /availability` and 1 `POST /restrictions` call per flush.
6. Incoming Channex webhooks hit `POST /api/webhooks/channex`, verified via `X-Hmac-Signature-256` over `<X-Hmac-Timestamp>.<rawBody>` within 5 minutes. Valid booking webhooks store the raw payload in `channel_booking_revisions` (unique on `revision_id`) and queue `jobs.ProcessChannexBookingRevision` (and/or `jobs.PullChannelRevisions`).
7. Booking ingestion runs under the same `unit_types FOR UPDATE` lock and availability checks as `CreateStay`:
   - Free unit found → stay created assigned to that unit.
   - No unit free (overbooking) → stay created with `unit_id = NULL` and `overbooked = true`, an `overbooking` channel alert is recorded, and staff with `reservations.manage` are notified.
   - Replayed or out-of-order revisions never duplicate stays or undo newer revisions.
   - Modifications update dates/guests/unit and apply night-price differences via `ChangeNightPrice` (reversing and reposting already-posted folio lines; never editing posted lines).
   - Cancellations mark the stay `cancelled` without editing posted folio lines and queue ARI updates for the freed dates.
   - OTA-collected payments (`payment_collect = "ota"`) post an idempotent advance payment (`ota-collected:{revision_id}`) through `RecordPayment`.
   - Revisions are acknowledged (`POST /booking_revisions/{id}/ack`) only after saving succeeds.

### 2. Door locks (TTLock)
1. Platform admin turns on `door-locks` for a property. When off, every door lock route returns `404`.
2. Platform credentials (`TTLOCK_BASE_URL`, `TTLOCK_CLIENT_ID`, `TTLOCK_CLIENT_SECRET`) come from `.env`. Missing keys log one warning at startup, show a warning on Settings → Door locks, and disable lock actions.
3. Staff with `locks.manage` sign in with the property's TTLock account (password hashed MD5 once to obtain OAuth tokens; password never stored; tokens encrypted via `go.laravel.com/crypt`), choose passcode mode (`generated` or `custom`), passcode length (4–9), and issue timing (`at_check_in` or `pre_arrival`), sync locks (`jobs.SyncDoorLocks`), link one lock per unit, issue/revoke/retry passcodes, and remote-unlock (gateway required).
4. Staff with `locks.view` view masked passcodes on Settings → Door locks and on `Stays/Show`, and reveal a passcode via a POST endpoint that logs `door_passcode.viewed` to `activity_logs` (never logging the code).
5. Automatic lifecycle via queued `jobs.SyncStayPasscodes`:
   - Check-in (or pre-arrival when configured): issues a timed passcode valid strictly from `check_in_time` on `arrival_date` to `check_out_time` on `departure_date` in the property time zone.
   - If TTLock fails, check-in still succeeds: passcode is saved `failed` with error text, staff with `locks.view` / `reservations.manage` are notified, and Retry is offered.
   - Checkout, cancel, no-show, early checkout: deletes passcode from TTLock (via gateway) or marks revoked with encrypted Delete PIN note (without gateway).
   - Unit move (`UpdateStayTimeline`): revokes passcode on old unit's lock and issues a new passcode on new unit's lock.
   - Scheduled `door-locks:expire` (every 5 minutes) expires past-end passcodes and cleans them from gateway locks.
6. Check-in details email includes the active door code when ready (without logging the code in `mail_logs` or `activity_logs`).

### 3. Concierge guest app
1. Staff with `concierge.manage` configure welcome message, arrival/departure instructions, house rules, emergency contact, and property Wi-Fi networks (passwords encrypted at rest) at `/p/{code}/settings/concierge`.
2. Staff with `reservations.manage` generate/copy or email the signed guest stay link (`guest.concierge.show`) from `Stays/Show`.
3. Guests open `GET /guest/{code}/stays/{stay}?expires=...&signature=...` (rate limited at 30 req/min, verified by `VerifyGuestStayLink`, no staff session).
4. The page renders only Roommah data: stay dates/unit/reference, check-in & check-out times, door code (or specific error + host contact if not ready), Wi-Fi networks (for active stays), house rules (concierge rules or active registration card terms), arrival/departure instructions, host contact, server-computed folio balance & summary, and signed links to pre-check-in and registration card.
5. Keep vendor offers and the marketplace off Concierge pages. The optional assistant is governed by the AI assistant spec.
6. On the signed stay page, guests complete existing pre-check-in, upload an ID and sign the card. Confirmed stays can check in after the property's check-in time and after paying collected taxes and the configured deposit. Use the existing stay transition and lock lifecycle.
7. Live Curlec checkout is the default. Staff can explicitly select Concierge test payments. Before check-in the server collects the required shortfall. In house it collects the positive posted folio balance. Curlec confirmation and the webhook share one idempotent posting. In-house payments are settlements.
8. A checked-in guest can ask staff to check them out. After check-out they can request a refund if the property enables it. Each type allows one open request per stay and uses the staff request queue. The guest sees the request status and resolution. A request does not post a refund.
9. After check-out, a guest can request an individual MyInvois e-invoice on a closed folio in the month it closed. The guest supplies buyer details for the invoice snapshot. Staff-side buyer data is not overwritten or exposed. Existing submissions prevent a duplicate send. Document creation, queueing and ledgers use the existing MyInvois actions.

## Rules

- **Tenant isolation:** Every staff route is under `/p/{code}` with `EnsurePropertyAccess` + `RequirePermission`; cross-property IDs return `404`.
- **Feature gates:** Channel routes require `features.ChannelManager`; door lock routes require `features.DoorLocks`. Off → `404`.
- **Money & ledger:** All money uses `numeric.Decimal`. Posted `folio_lines` are never edited or deleted; OTA modifications reprice posted nights via reversal + corrected line (`ChangeNightPrice`). OTA-collected payments post via `RecordPayment` with unique idempotency key `ota-collected:{revision_id}` and write `LogActivity`.
- **Secrets & PII:** API keys, webhook secrets, TTLock tokens, Wi-Fi passwords, and door passcodes are never logged in `activity_logs`, `mail_logs`, or `slog`. Passcodes, TTLock tokens, revoke notes, and Wi-Fi passwords are encrypted with `go.laravel.com/crypt`.
- **Outbox & queues:** Every outbound Channex and TTLock sync runs in a queued job with HTTP timeouts and retry/backoff handling, never inside a web request.
- **No network in tests:** All Channex and TTLock tests use `go.laravel.com/httpclienttest` with `PreventStrayRequests()`.

## Data

### Permissions (`models/role.go` + backfill migration)
- `channels.view` (Owner, Manager)
- `channels.manage` (Owner, Manager)
- `locks.view` (Owner, Manager, Operations)
- `locks.manage` (Owner, Manager)
- `concierge.manage` (Owner, Manager)

### Tables
- `stays` (altered): `unit_id` nullable, `overbooked boolean default false not null`
- `stay_nights` (altered): `unit_id` nullable
- `channel_properties`: property-scoped Channex property linkage, sync timestamps, pause window, error
- `channel_connections`: property-scoped OTA connections (Airbnb, Booking.com, Agoda, Expedia, Hostelworld), Channex channel ID, hotel/listing ID, status
- `channel_unit_type_mappings`: property-scoped `unit_type_id` ↔ `external_room_type_id`
- `channel_rate_plan_mappings`: property-scoped `(rate_plan_id, unit_type_id)` ↔ `external_rate_plan_id` + `sell_mode`
- `channel_ota_mappings`: property-scoped OTA room/rate/occupancy mapping lines
- `channel_ari_changes`: property-scoped outbox for coalesced ARI pushes (`date_from`, `date_to`, `sent_at`, `task_id`, `attempts`, `last_error`)
- `channel_booking_revisions`: property-scoped raw jsonb revisions (unique `revision_id`), `revision_order`, `processed_at`, `acknowledged_at`, `stay_id`, `error`
- `channel_alerts`: property-scoped alerts (`overbooking`, `non_acked_booking`, `booking_unmapped_room`, `booking_unmapped_rate`, `sync_error`, `rate_error`, `ota_payment_not_posted`) with raw jsonb payload
- `door_lock_connections`: property-scoped TTLock OAuth tokens (encrypted), mode, length, issue timing
- `door_locks`: property-scoped lock inventory, nullable unique `unit_id`, battery, `has_gateway`
- `door_passcodes`: property-scoped timed passcodes, encrypted `code_encrypted` and `revoke_note_encrypted`, unique `idempotency_key`, window (`starts_at`, `ends_at`), status
- `property_concierge_settings`: property-scoped welcome, arrival/departure instructions, house rules, emergency contact
- `property_wifi_networks`: property-scoped Wi-Fi SSIDs, encrypted passwords, `is_main`, `is_active`

## Pages and routes

### Staff routes (`/p/{code}/...`)
- Channels (behind `ChannelManager` + `channels.view` / `channels.manage`):
  - `GET /settings/channels` (`Settings/Channels.tsx`)
  - `GET /settings/channels/certification` (`Settings/ChannelCertification.tsx`)
  - `POST /settings/channels/structure-sync`
  - `POST /settings/channels/full-sync`
  - `POST /settings/channels/connections`
  - `PUT /settings/channels/connections/{connection}/mappings`
  - `POST /settings/channels/connections/{connection}/activation`
  - `DELETE /settings/channels/connections/{connection}/activation`
  - `POST /settings/channels/revisions/{revision}/retry`
  - `POST /settings/channels/alerts/{alert}/resolve`
- Door locks (behind `DoorLocks` + `locks.view` / `locks.manage`):
  - `GET /settings/door-locks` (`Settings/DoorLocks.tsx`)
  - `PUT /settings/door-locks/connection`
  - `POST /settings/door-locks/sync`
  - `PUT /settings/door-locks/locks/{lock}/unit`
  - `POST /settings/door-locks/locks/{lock}/unlock`
  - `POST /settings/door-locks/passcodes`
  - `POST /settings/door-locks/passcodes/{passcode}/revoke`
  - `POST /settings/door-locks/passcodes/{passcode}/retry`
  - `POST /stays/{stay}/passcodes/sync`
  - `POST /stays/{stay}/passcodes/{passcode}/reveal`
- Concierge (behind `concierge.manage` / `reservations.manage`):
  - `GET /settings/concierge` (`Settings/Concierge.tsx`)
  - `PUT /settings/concierge`
  - `POST /settings/concierge/wifi`
  - `PUT /settings/concierge/wifi/{network}`
  - `DELETE /settings/concierge/wifi/{network}`
  - `POST /stays/{stay}/concierge-link`

### External & Guest routes
- `POST /api/webhooks/channex` (Channex HMAC-SHA256 verified, no session/CSRF)
- `GET /guest/{code}/stays/{stay}` (Concierge guest page, `Guest/Concierge.tsx`, signed URL + rate limited)

## Tests

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `tests/feature/channex_channels_test.go` | `EnsureChannelManagerIsActiveTest`, `SyncChannelStructureTest`, `SaveChannelMappingTest` | Feature gate 404, missing keys graceful off, permissions 403 & cross-property 404, structure sync, Airbnb & OTA connection/mapping/activation, certification checklist |
| `tests/feature/channex_ari_sync_test.go` | `RecordChannelAriChangeTest`, `FlushChannelAriTest` | Domain mutations queue ARI, coalesced single-call availability + restrictions push, 429/5xx backoff without dropping, 500-day full sync |
| `tests/feature/channex_booking_ingestion_test.go` | `ChannexWebhookTest`, `IngestChannelBookingTest`, `PostOtaCollectedPaymentTest` | HMAC verification, replay & out-of-order idempotency, overbooking unassigned + alert + staff notification, modification repricing posted nights via reversals, cancellation, OTA-collected payment |
| `tests/feature/ttlock_door_locks_test.go` | `DoorLockSettingsTest`, `StayPasscodesTest`, `TtlockApiTest` | Feature gate 404, missing keys graceful off, permissions 403 & cross-property 404, token exchange (no password stored), property TZ validity window, check-in/pre-arrival/checkout/cancel/unit-move lifecycle, TTLock failure keeps check-in + retry, reveal audit log, check-in email passcode |
| `tests/feature/concierge_guest_app_test.go` | `ConciergeStayTest`, `ConciergeGuideContentTest`, `ConciergeSettingsTest` | Signed link isolation, rate limiting, stay details + door code (and specific error) + Wi-Fi + house rules + check-out time + folio balance, staff settings CRUD + 403/404, no vendor, marketplace or AI-chat copy for properties with the assistant off |

## Open questions

None (all autonomous decisions recorded in [decisions.md](../decisions.md)).
