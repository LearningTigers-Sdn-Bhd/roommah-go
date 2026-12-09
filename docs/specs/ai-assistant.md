# AI assistant

**Scope:** Port (from [features.md](../features.md#35-ai-assistant))
**Status:** Building (Slice 1: Foundation)

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs:
  - `docs/35-ai-assistant/01-overview.md`
  - `docs/35-ai-assistant/02-agent-and-tools.md`
  - `docs/35-ai-assistant/03-places-and-routes.md`
  - `docs/35-ai-assistant/04-usage-and-cost.md`
  - `docs/35-ai-assistant/05-eval.md`
  - `docs/35-ai-assistant/06-contacts.md`
- Code (read for behaviour only):
  - `app/Actions/AiAssistant/*` (27 actions: key management, scopes, connections, threads, turns, handover, escalation, API messaging, contacts, retention purges)
  - `app/Services/AiAssistant/*` (`AiScopes`, `AiKeyProvider`, `AiMonthlyCap`, `AiMonthlyUsage`, `AiTurnCost`, `AiUsageReport`, `AiHandoverMessage`, `AiReplyGate`, `AiReplyCheck`, `AiThreads`, `AiThreadList`, `AiContactList`, `AiContactGuestMatches`, `AssistantInstructions`)
  - `app/Ai/Agents/*` (`PropertyAssistant`, `OpenAiKeyCheck`, `GuestReplyCheck`) and `app/Ai/Tools/*`
  - `config/ai-pricing.php`, `app/Features/AiAssistant.php`, `app/Enums/Ai*.php`
- Tests (the expected results):
  - `tests/Feature/AiAssistant/AiKeyTest.php`
  - `tests/Feature/AiAssistant/AiAssistantSettingsTest.php`
  - `tests/Feature/AiAssistant/AiUsageTest.php`
  - `tests/Feature/AiAssistant/AiChatApiTest.php`
  - `tests/Feature/AiAssistant/AiHandoverTest.php`
  - `tests/Feature/AiAssistant/AiChatsInboxTest.php`
  - `tests/Feature/AiAssistant/AiStayToolsTest.php`
  - `tests/Feature/AiAssistant/AiQuoteToolsTest.php`
  - `tests/Feature/AiAssistant/AiContactsTest.php`

## Slices

This module ships in three slices:

| Slice | Scope | Status |
| --- | --- | --- |
| **Slice 1 — Foundation** | `AiAssistant` property feature flag, encrypted per-property OpenAI key (save/test/remove/mark failing), platform experimental switches, admin scope allow/stop & property scope enable/disable, handover message setting, AI connections (create/revoke with one-time hashed bearer token), usage & cost recording (`ai_threads`, `ai_turns`, `ai_turn_tools`), monthly USD cap & 80% near-cap warning notification, monthly usage report, staff Settings › AI assistant pages (General, Places, Capabilities, Usage + status rail), and Admin property AI scopes & Chat API connections UI. | **Building (this task)** |
| **Slice 2 — Agent, tools, threads, handover and escalation** | Plain `net/http` OpenAI Responses/Chat agent loop (max 4 tool calls per turn, `store: false`), `ai_messages` table with `jsonb` raw AI provider messages, `AssistantInstructions` from Concierge guide & sellable unit types, tools (`PropertyFacts`, `CheckUnitsAndPrices`, `SendQuoteLink`, `ReadMyStay`, `MakeGuestRequest`, `HandOver`, `DailyNumbers`, `HowTo`), `ReplyInAiThread`, `EscalateAiThread`, `AddToAiHandover`, `ResolveAiThread`, `CloseAiThread`, `CloseQuietAiThreads` (7d/24h), `PurgeAiMessageText` (90d), `ai.escalated` webhook event, and Chat handovers staff inbox (`/p/{code}/ai-chats`). | Planned |
| **Slice 3 — Places and routes, contacts, eval, API threads** | Guest Concierge lobby & stay chat UI, quote links (`concierge_quotes` + checkout confirm), Booking website chat route, Staff helper (`Ask Roommah`), Chat API (`POST /api/ai/v1/messages` using API tokens & idempotency, `FindOrStartApiThread`, encrypted WhatsApp phone extraction, `GuestReplyCheck` reply cleaner), Chat contacts (`ai_contacts`, linking/unlinking to guests, guest merge repointing), and manual opt-in Go eval suite (never run in CI). | Planned |

## What changes for short-term rentals

- **Domain vocabulary:** Use "unit" / "unit type" (`unit-quotes`, "Unit quotes"), "property", "team" (default handover message: `"Good question! I've passed this to our team so they can help you personally. You can also contact them directly."`), and "Roommah" ("Staff (Ask Roommah)") instead of hotel / room / front desk / Estatell.
- **No Concierge feature flag:** Roommah enables the guest Concierge stay page on every property by default (Decision 36), so the `concierge` AI scope requires only `ai-assistant` (not a separate Concierge feature flag). `booking-engine` still requires `features.BookingEngine`.
- **Plain HTTP provider client:** Go calls OpenAI directly over `go.laravel.com/httpclient` (built on `net/http`) in `integrations/openai` with zero external AI SDK modules.
- **Standalone AI connection tokens:** `ai_connections` stores its own SHA-256 `token_digest` (prefix `rm_ai_`, matching `booking_clients` in `actions/booking/clients.go`) so Slice 1 does not couple to the parallel API tokens branch; revoking clears `token_digest` and sets `revoked_at`.
- **Booking totals in Usage:** Roommah links `ai_turns.stay_id` to `stays(id)` and sums `stay_nights.amount` using `numeric.Decimal`.
- **Permission for handover notifications (Slice 2):** Roommah uses `reservations.view` (operations staff) instead of `front-desk.view` (Decision 23).

## Behaviour

### Slice 1 (Foundation)

1. **Feature flag (`ai-assistant`):** Off by default per property. Platform admins toggle it on `/admin/properties/{code}/features`. When off, all `/p/{code}/settings/ai-assistant*` routes and `/admin/properties/{code}/chat-api*` return `404`, and `SetScopeAllowed` refuses changes. Turning it off preserves all stored data.
2. **Experimental place switches:** Platform admins control `ai_booking_website_enabled` (`booking-engine`) and `ai_staff_helper_enabled` (`staff`, `daily-numbers`, `how-to`) on `/admin/settings`. Unreleased scopes are hidden from both Admin property features and Property settings, refused by `SetScopeAllowed` and `SetScopesEnabled`, and evaluate to off while keeping existing DB rows intact.
3. **Provider key (BYOK, OpenAI):**
   - Staff with `settings.manage` save a key on Settings › AI assistant (General). Key is trimmed, must start with `sk-` (`"An OpenAI API key starts with sk-."`), is encrypted via `go.laravel.com/crypt`, never logged, never flashed on validation error, and shown only masked (`sk-…a1b2`).
   - Saving resets status/checked timestamp, logs `ai-assistant.key-saved`, and immediately calls OpenAI (`POST /v1/responses`, `max_output_tokens: 16`, `store: false`, prompt `"OK"`).
   - `2xx` marks status `working`; `401`, `402`, or `429` with `insufficient_quota` marks `failing`; network errors / timeouts / `5xx` / rate-limit `429` leave status unchanged (`nil` / not tested) and report the error.
   - Staff tap **Test key** (`POST .../key/test`) to re-test; passing moves `failing` back to `working`.
   - Staff tap **Remove key** (`DELETE .../key`, with confirm dialog) to clear encrypted key, status, and checked timestamp, turning every place off, logged as `ai-assistant.key-removed`.
   - `MarkAIKeyFailing` marks a key `failing` once (idempotent if already failing) and dispatches `ai_key_failing` notification to active staff with `settings.manage`.
4. **Scopes (two-layer gate):**
   - Platform admins allow or stop each released scope (`PUT /admin/properties/{code}/ai-scopes/{scope}`, behind 2FA check). Stopping preserves the property's `enabled` flag. Logged as `ai-assistant.scope-allowed` / `ai-assistant.scope-stopped`.
   - Staff with `settings.manage` enable/disable allowed non-admin scopes on the Places and Capabilities tabs (`PUT .../scopes`). Submitting any unallowed/unreleased/admin-only scope is refused with no writes. Unknown scopes fail validation (`422`). Logged as `ai-assistant.scopes-updated` with changed scope names.
   - `api` (Chat API) is admin-only: allowed means on, `enabled` is ignored, and property Places tab omits it; the status rail shows a read-only Chat API connection count when allowed.
   - A scope is effectively on (`IsOn`) iff `ai-assistant` is active, property has a saved key, scope is released, required feature is active, row is `allowed` (and `enabled` unless admin-only), and any parent place scope is also on.
5. **Handover message:** Staff with `settings.manage` save `ai_handover_message` (`PUT .../handover-message`, max 2,000 chars). Blank clears it to `NULL` so the built-in default text is used. Logged as `ai-assistant.handover-message-saved` when changed.
6. **AI connections (Admin Chat API):**
   - Visible at `/admin/properties/{code}/chat-api` only while `ai-assistant` is active and `api` scope is allowed (otherwise `404`).
   - Platform admin creates a named connection (`POST .../chat-api/connections`, max 100 chars). Returns a one-time `rm_ai_<64 hex>` bearer token via Inertia flash; only SHA-256 `token_digest` is stored. Logged as `api-access.token-created` without the token.
   - Platform admin revokes a connection (`DELETE .../chat-api/connections/{connection}`). Sets `revoked_at = now` and clears `token_digest = NULL`. Cross-property connection returns `404`. Logged as `api-access.token-revoked`.
7. **Usage recording, monthly cap, and near-cap warning:**
   - `RecordAITurn` inserts an `ai_turns` row and any `ai_turn_tools` rows inside a transaction, deriving outcome automatically when omitted (`failed` if any tool failed, `escalated` if `HandOver` ran, `quote-sent` if `SendQuoteLink` sent a quote, else `answered`) and computing `cost_micros` from token counts and the model price table.
   - Staff with `settings.manage` set the monthly cap in USD (`PUT .../monthly-cap`, `>= 0.01`, up to 2 decimal places; blank clears to no cap). Stored as `ai_monthly_cap_micros` (`dollars * 1,000,000`). Logged as `ai-assistant.cap-set`.
   - `MonthlyUsageMicros` sums `ai_turns.cost_micros` for the current calendar month in the property's time zone. `CapReached` is true when `cap != nil && spent >= cap`. `BlockedOutcome` returns `cap-reached` if cap reached, else `failed` if key status is `failing`, else nil.
   - When a turn costs `> 0`, `WarnAICapNearlyReached` checks if `spent * 100 >= cap * 80`. If so, it atomically claims the month with a conditional `UPDATE property_settings SET ai_cap_warned_at = now WHERE id = ? AND (ai_cap_warned_at IS NULL OR ai_cap_warned_at < monthStartUTC)` and sends `ai_cap_nearly_reached` (in-app + mail, respecting user notification preferences) once per calendar month to active staff with `settings.manage`.
8. **Usage tab (`GET .../usage?month=YYYY-MM`):**
   - Defaults to current month in the property's time zone; invalid `month` fails validation.
   - Aggregates totals (`spentUsd`, `capPercent`, `turns`, `threads`), by place, by thread language, all outcomes in enum order, tool runs & failures, and stays booked from quotes (`ai_turns.stay_id`) with unit totals in property currency. Shows counts and amounts only, never message text.

### Slice 2 & Slice 3 (Summary)

- **Slice 2:** OpenAI tool-calling agent loop (max 4 tools per turn), `ai_messages` (`raw_payload jsonb` for raw AI provider messages), knowledge builder from Concierge guide & unit types, read-only tools & `HandOver`, handover escalation + `ai.escalated` webhook, daily `CloseQuietAiThreads` (7d open / 24h API) & `PurgeAiMessageText` (90d), staff Chat handovers inbox (`/p/{code}/ai-chats`, `ai-chats.close` permission).
- **Slice 3:** Concierge lobby & stay chat endpoints/Sheet, quote links (`concierge_quotes`), Booking website chat endpoint, Staff helper (`Ask Roommah`), `POST /api/ai/v1/messages` with idempotency + `GuestReplyCheck`, `ai_contacts` directory/contact page/guest linking & merge repointing, and opt-in live Go eval suite (`AI_EVAL_OPENAI_KEY`).

## Rules

- **Cost calculation (`AITurnCostMicros`):** Model prices are USD per 1,000,000 tokens, which equals micros per token.
  - `gpt-6-luna`: input `0.10`, cached input `0.01`, output `0.50` USD/1M tokens.
  - Formula using `numeric.Decimal` (half-away-from-zero `Round(0)`):
    `uncached = max(0, input_tokens - cached_input_tokens)`
    `cost_micros = round(uncached * input_price + cached_input_tokens * cached_input_price + output_tokens * output_price)`
  - Worked example (from Estatell `AiUsageTest`): `10,000` input tokens, `0` cached, `0` output on `gpt-6-luna` -> `10,000 * 0.10 = 1,000` micros (`US$ 0.00` rounded to 2dp).
  - Worked example: `12,400,000` micros -> `"12.40"` USD; `1,234,567` micros -> `"1.23"` USD.
  - Unknown model -> `0` micros.
- **Monthly cap conversion (`CapToMicros` / `MicrosToDollars`):**
  - `"20.50"` USD -> `20,500,000` micros; `""` -> `nil` (no cap); `"0"` -> validation error (`>= 0.01`).
  - `20,000,000` micros -> `"20.00"` USD; `12,400,000 / 20,000,000` -> `62%`.
  - Near-cap threshold: `spentMicros * 100 >= capMicros * 80` (integer arithmetic, exact 80%).
  - Example from Estatell `AiUsageTest`: cap `10,000` micros; `6,000 + 1,000 = 7,000` (70%) sends nothing; `+ 1,000 = 8,000` (80%) sends 1 notification (`spentUsd: "0.01"`, `capUsd: "0.01"`); `+ 1,000 = 9,000` sends nothing more that month; next calendar month in `Asia/Kuala_Lumpur` (`2026-10-31 16:30 UTC` = `2026-11-01 00:30 MYT`) resets and sends again at `7,000 + 1,000 = 8,000`.
- **Time zone boundaries:** Calendar months are computed in `property_settings.time_zone` (converted to UTC bounds `[monthStart, nextMonthStart)`). Example from Estatell: `2026-09-30 17:00 UTC` = `2026-10-01 01:00 MYT` (counts in October); `2026-09-30 15:00 UTC` = `2026-09-30 23:00 MYT` (counts in September).
- **Thread status transitions (`AIThreadStatus`):** `open` -> `escalated | closed`; `escalated` -> `open | closed`; `closed` -> none.
- **Key status (`AIKeyStatus`):** `nil` (not tested), `working` (green), `failing` ("Not working", red).

## Data

All tables are scoped by `property_id` (FK -> `properties(id)`). No `jsonb` columns in Slice 1 (Slice 2's `ai_messages.raw_payload` will use `jsonb` under the "raw AI provider messages" rule).

### Altered table: `property_settings`

- `ai_openai_key_encrypted` (`text`, nullable) — encrypted via `go.laravel.com/crypt`, never serialized (`json:"-"`)
- `ai_key_status` (`varchar(20)`, nullable) — `working` | `failing`
- `ai_key_checked_at` (`timestamp`, nullable)
- `ai_monthly_cap_micros` (`bigint`, nullable) — CHECK `> 0` when non-null
- `ai_cap_warned_at` (`timestamp`, nullable)
- `ai_handover_message` (`text`, nullable)

### New tables (Slice 1)

- `property_ai_scopes`: `id`, `property_id`, `scope` (`varchar(40)`), `allowed` (`bool default false`), `enabled` (`bool default false`), `timestamps`. Unique `(property_id, scope)`.
- `ai_connections`: `id`, `property_id`, `name` (`varchar(100)`), `token_digest` (`varchar(64)`, nullable, unique), `last_used_at` (nullable), `revoked_at` (nullable), `timestamps`. Index `(property_id, revoked_at)`.
- `ai_threads`: `id` (`varchar(36)` PK, UUIDv7), `property_id`, `place` (`varchar(32)`), `status` (`varchar(20)`, default `'open'`), `stay_id` (nullable FK -> `stays`), `user_id` (nullable FK -> `users`), `ai_connection_id` (nullable FK -> `ai_connections`), `external_ref_hash` (`varchar(64)`, nullable), `channel` (`varchar(20)`, nullable), `guest_name` (`varchar(100)`, nullable), `guest_phone_encrypted` (`text`, nullable), `language` (`varchar(16)`, nullable), `escalated_at` (nullable), `handover_summary` (`text`, nullable), `resolved_at` (nullable), `resolved_by_user_id` (nullable FK -> `users`), `last_message_at`, `timestamps`. Indexes `(property_id, status, last_message_at)` and `(property_id, external_ref_hash)`.
- `ai_turns`: `id`, `property_id`, `ai_thread_id` (FK -> `ai_threads`), `place` (`varchar(32)`), `language` (`varchar(16)`, nullable), `model` (`varchar(80)`), `input_tokens` (`int`), `output_tokens` (`int`), `cached_input_tokens` (`int`), `cost_micros` (`bigint`), `outcome` (`varchar(24)`), `duration_ms` (`int`), `stay_id` (nullable FK -> `stays`), `created_at`. Indexes `(property_id, created_at)` and `(ai_thread_id)`.
- `ai_turn_tools`: `id`, `ai_turn_id` (FK -> `ai_turns` cascade delete), `tool` (`varchar(40)`), `succeeded` (`bool`). Index `(ai_turn_id)`.

### Planned tables (Slices 2–3)

- Slice 2: `ai_messages` (`id`, `property_id`, `ai_thread_id`, `role`, `content`, `raw_payload jsonb`, `created_at`).
- Slice 3: `ai_contacts`, `concierge_quotes`, `concierge_quote_children`.

## Pages and routes

### Slice 1 Staff Settings (`RequireFeature{AiAssistant}` + `settings.manage`)

| Method & Path | Handler | Inertia page |
| --- | --- | --- |
| `GET /p/{code}/settings/ai-assistant` | `aiassistantsettings.Index` | `Settings/AiAssistantGeneral` |
| `GET /p/{code}/settings/ai-assistant/places` | `aiassistantplaces.Index` | `Settings/AiAssistantPlaces` |
| `GET /p/{code}/settings/ai-assistant/capabilities` | `aiassistantcapabilities.Index` | `Settings/AiAssistantCapabilities` |
| `GET /p/{code}/settings/ai-assistant/usage` | `aiassistantusage.Index` | `Settings/AiAssistantUsage` |
| `PUT /p/{code}/settings/ai-assistant/key` | `aiassistantkeys.Update` | Redirect back + flash |
| `DELETE /p/{code}/settings/ai-assistant/key` | `aiassistantkeys.Destroy` | Redirect back + flash |
| `POST /p/{code}/settings/ai-assistant/key/test` | `aiassistantkeytests.Store` | Redirect back + flash |
| `PUT /p/{code}/settings/ai-assistant/monthly-cap` | `aiassistantcaps.Update` | Redirect back + flash |
| `PUT /p/{code}/settings/ai-assistant/handover-message` | `aiassistanthandover.Update` | Redirect back + flash |
| `PUT /p/{code}/settings/ai-assistant/scopes` | `aiassistantscopes.Update` | Redirect back + flash |

Adapted from Estatell `resources/js/pages/settings/ai-assistant/{general,places,capabilities,usage}.tsx` into Roommah's `AppLayout` + `components/pms/ai-assistant/` (status rail, tab bar, scope switches, usage tables).

### Slice 1 Platform Admin (`EnsurePlatformAdmin`, writes behind `RequireSupportTwoFactor`)

| Method & Path | Handler | Inertia page |
| --- | --- | --- |
| `GET /admin/settings` | `adminsettings.Edit` | `Admin/Settings` (adds experimental AI switches) |
| `GET /admin/properties/{code}/features` | `adminfeatures.Edit` | `Admin/PropertyFeatures` (adds AI key status + released scope toggles + Chat API link) |
| `PUT /admin/properties/{code}/ai-scopes/{scope}` | `adminaiscopes.Update` | Redirect back + flash |
| `GET /admin/properties/{code}/chat-api` | `adminchatapi.Index` | `Admin/PropertyChatApi` |
| `POST /admin/properties/{code}/chat-api/connections` | `adminaiconnections.Store` | Redirect back + one-time token flash |
| `DELETE /admin/properties/{code}/chat-api/connections/{connection}` | `adminaiconnections.Destroy` | Redirect back + flash |

## Tests

### Slice 1 (`tests/feature/aiassistant/`)

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `TestAIKeyRoutesRequireFeaturePermissionAndPropertyScope` | `AiKeyTest` (route guards) | Feature off -> 404; missing `settings.manage` -> 403; cross-property -> 404 |
| `TestSaveAIKeyEncryptsTestsAndMasksKey` | `AiKeyTest` (save/encrypt/mask) | Saves encrypted, tests via faked OpenAI HTTP, masks `sk-…a1b2`, logs without key |
| `TestRefusedKeyIsSavedAsFailing` | `AiKeyTest` (401 & 429 insufficient_quota) | Refused key saved as `failing`, sends Bearer header |
| `TestUnreachableOpenAIKeepsKeyUntested` | `AiKeyTest` (connection error) | Network failure leaves key saved with `nil` status |
| `TestRetestingFailingKeyMarksWorking` | `AiKeyTest` (retest) | `POST .../key/test` returns failing key to `working` |
| `TestKeyValidationRequiresSkPrefix` | `AiKeyTest` (validation) | Non-`sk-` key rejected without calling OpenAI |
| `TestRemoveAIKeyTurnsPlacesOffAndLogs` | `AiKeyTest` (remove) | Clears key/status/checked_at, `IsOn` becomes false, logs removal |
| `TestMonthlyCapSavedInUSDAndClearedWhenBlank` | `AiKeyTest` (monthly cap) | `20.50` -> `20500000`, blank -> `nil`, `0` -> validation error |
| `TestStatusRailShowsPlacesAndMonthlySpendAcrossTabs` | `AiKeyTest` (status rail) | `12400000` / `20000000` -> `12.40` USD, `62%`, excludes admin-only `api` from hotel places |
| `TestMarkAIKeyFailingNotifiesSettingsManagersOnce` | `AiKeyTest` (mark failing) | First call returns true & notifies `settings.manage`; second returns false |
| `TestSettingsRoutesReturn404WhenFeatureOffAndCheckPermissions` | `AiAssistantSettingsTest` (guards) | Feature off -> 404; non-settings staff -> 403; other property -> 404 |
| `TestTabsShowOnlyAllowedScopesWithRequiredFeatures` | `AiAssistantSettingsTest` (tab filtering) | Places & Capabilities tabs filter by allowed + released + required feature |
| `TestPropertyEnablesAndDisablesAllowedScopes` | `AiAssistantSettingsTest` (toggle & reject) | Updates allowed scopes + logs; rejects unallowed scope with no writes; rejects unknown scope |
| `TestHandoverMessageSaveAndClear` | `AiAssistantSettingsTest` (handover message) | Trims and saves; blank clears to nil; logs changes |
| `TestScopeIsOnRequiresFeatureRequiredFeatureParentBothLayersAndKey` | `AiAssistantSettingsTest` (`AiScopes::isOn`) | Full truth table for feature, required feature, parent place, allowed, enabled, key |
| `TestAdminAllowsAndStopsScopePreservingPropertySwitch` | `AiAssistantSettingsTest` (admin allow/stop) | Allow/stop logs, preserves `enabled`, refuses when feature off, non-admin -> 404 |
| `TestAdminFeaturesShowsKeyStatusNeverKey` | `AiAssistantSettingsTest` (admin key status) | Shows `none`/`working` badge, never leaks secret |
| `TestExperimentalPlacesHiddenUntilPlatformSwitchOn` | `AiAssistantSettingsTest` (experimental) | Unreleased scopes hidden & refused until platform setting toggled on |
| `TestAdminCreatesAndRevokesAIConnections` | `AiChatApiTest` (admin connections) | Creates hashed `rm_ai_` token flashed once, revokes & deletes digest, 404 when switch off or cross-property |
| `TestUsageTabAggregatesMonthInPropertyTimeZone` | `AiUsageTest` (monthly aggregation) | MYT boundary (`17:00 UTC` vs `15:00 UTC`), places, languages, outcomes, tools, bookings unit total, invalid month |
| `TestNearCapWarningSentOncePerMonthAt80Percent` | `AiUsageTest` (80% warning & prefs) | 70% silent, 80% notifies `settings.manage` once (not other roles), respects mail opt-out, resets next MYT month, silent without cap |

## Open questions

- None for Slice 1. PDPA wording for guest messaging remains an open pre-launch check before Slice 2/3 goes live.
