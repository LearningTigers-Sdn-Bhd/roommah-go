# Phase 3a: Operations, Turnovers, Notifications, and Pre-Check-In

**Scope:** Core (modules 18, 19, 04, 16 in [features.md](../features.md))
**Status:** Done

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- **18 Operations (Dashboard, Stay View Calendar, Timeline Editing, Daily Lists)**
  - Docs: `docs/18-front-desk/01-check-in-and-check-out.md`, `02-room-and-bed-assignment.md`, `03-stay-view.md`, `04-dashboard.md`, `07-timeline-editing.md`
  - Code: `app/Services/Dashboard/`, `app/Services/StayView/`, `app/Actions/FrontDesk/MoveUnit.php`, `ChangeUnitDates.php`, `ExtendStay.php`, `MoveUnitStay.php`
  - Tests: `tests/Feature/FrontDesk/DashboardTest.php`, `DashboardTodoTest.php`, `FrontDeskRoomMoveTest.php`, `FrontDeskStayDatesTest.php`, `FrontDeskMoveStayTest.php`, `tests/Feature/StayView/StayViewQueryTest.php`, `StayViewTimelineTest.php`
- **19 Cleaning Turnovers**
  - Docs: `docs/19-housekeeping/01-room-status-board.md`, `03-cleaning-times.md`
  - Code: `app/Actions/Housekeeping/`, `app/Services/Housekeeping/`
  - Tests: `tests/Feature/Housekeeping/HousekeepingBoardTest.php`, `RoomStatusTest.php`, `RoomCleaningTest.php`, `HousekeepingNotificationsTest.php`
- **04 Guest Emails and Core Notifications**
  - Docs: `docs/04-notifications/01-notification-types.md`, `02-notification-preferences.md`, `03-mail-log.md`, `04-guest-emails.md`, `05-in-app-notifications.md`
  - Code: `app/Notifications/`, `app/Actions/Notifications/`, `app/Actions/FrontDesk/SendStayCheckOutEmail.php`
  - Tests: `tests/Feature/Notifications/NotificationTypesTest.php`, `NotificationPreferencesTest.php`, `MailLogTest.php`, `GuestEmailSettingsTest.php`, `NotificationInboxTest.php`
- **16 Online Pre-Check-In and Registration Cards**
  - Docs: `docs/16-registration/01-card-fields.md`, `02-terms-documents-and-presets.md`, `04-signing-flow.md`
  - Code: `app/Actions/Registration/`, `app/Actions/Kiosk/IssueBookingPreCheckInToken.php`
  - Tests: `tests/Feature/Registration/RegistrationCardTest.php`, `RegistrationCardSigningTest.php`, `RegistrationTermsTest.php`

## What changes for short-term rentals

- **No front desk, no dorm beds, no day use.** All screens use short-term-rental terminology: *units*, *operations*, *cleaning turnovers*, and *pre-check-in*.
- **Cleaning turnovers replace daily hotel housekeeping.** Tasks are created automatically and idempotently on guest check-out (`departure`) and during the night audit (`night_audit`), plus optional manual tasks. Each turnover tracks assignment, start/finish times, remarks, maintenance flags, and inspection. The `cleaning` role (previously `units.view`-only) receives `cleaning.view`, `cleaning.update`, and `notifications.view`, and lands directly on `/p/{code}/cleaning` after sign-in.
- **Timeline editing works directly in the browser without new packages.** Drag-to-move (unit reassignment) and edge-drag-to-resize (extend/shorten dates) use native pointer events with a server preview and confirm dialog. Every write locks the stay and unit type(s), checks availability excluding the stay itself, reprices added nights via `QuoteStay`, and never mutates posted folio lines.
- **Guest emails and staff notifications use Laravel for Go's built-in `go.laravel.com/mail` and `go.laravel.com/notification`, queued.** All sends are recorded in `mail_logs` without guest PII (no raw email, name, phone, or document number in `mail_logs`, `activity_logs`, or application logs).
- **Online pre-check-in replaces desk/kiosk hardware.** Signed, expiring URLs (`go.laravel.com/urls`) scoped to a single stay let the guest update contact details, upload identity documents (reusing Phase 2 `actions.AddIdentityDocument` encryption and private storage), accept house rules, and sign the registration card without a staff session.

## Behaviour

### Part 1: Dashboard, Stay View Calendar, Timeline Editing, Daily Operations (18)

1. **Dashboard (`GET /p/{code}/dashboard`, `reservations.view`):**
   - Uses `prop.BusinessDate` throughout (never wall-clock calendar date).
   - Shows Night Audit alert banner when the last audit failed, readiness blockers exist, or the business date is behind the property's local calendar date.
   - Displays four live summary tiles:
     - **Arrivals**: confirmed vs total arriving on business date (links to `/p/{code}/operations?tab=arrivals`).
     - **Departures**: still checked-in vs total departing on business date (links to `/p/{code}/operations?tab=departures`).
     - **Turnovers** (shown when actor has `cleaning.view`): dirty units, pending/in-progress turnovers, to-inspect count, blocked count (links to `/p/{code}/cleaning`).
     - **Month summary**: posted non-tax charge revenue (`folio_lines` posted this month to business date) and booked nights (`stay_nights` staying in this month for live stays).
   - Shows **Tonight & 7-night occupancy** from `UnitTypeAvailability`.
   - Shows **To do today** prioritized list: overdue departures, arrivals, due departures, and open audit folio warnings, each with direct action links.
2. **Stay View Calendar (`GET /p/{code}/calendar`, `reservations.view`):**
   - Multi-unit tape chart for a date window (`?start=YYYY-MM-DD&days=14`, clamped 7–31 days, defaulting to `prop.BusinessDate`).
   - Rows for all active (non-archived) units with unit group, unit type, and housekeeping status; client-side grouping (`none`, `unit_group`, `unit_type`) and filtering (search, unit group, unit type, housekeeping status) with zero extra requests.
   - Displays stay bars (`confirmed`, `checked_in`, `checked_out`), open unit blocks, nightly rates from the selected active rate plan, and a per-night occupancy/availability footer row.
   - Clicking a stay opens a peek sheet with summary, balance, and quick links; clicking an empty cell (on or after business date) lets staff with `reservations.manage` start a pre-filled booking or staff with `units.block` block the unit.
3. **Timeline Editing (`POST /p/{code}/stays/{stay}/timeline-preview`, `PUT /p/{code}/stays/{stay}/timeline`, `reservations.manage`):**
   - Supports moving a stay to another unit (same or rate-plan-linked unit type), shifting dates (confirmed stays only), or extending/shortening departure (confirmed or checked-in stays).
   - Preview endpoint computes availability, price delta, added/removed nights, and rate restriction violations without writing anything.
   - Update endpoint runs in a single transaction with `FOR UPDATE` locks on the stay and involved unit type(s) (locked in ascending ID order to prevent deadlocks):
     - Refuses `cancelled`, `no_show`, or `checked_out` stays (`ErrStayNotEditable`).
     - Refuses moving arrival of a `checked_in` stay (`ErrArrivalLocked`) or moving arrival before business date (`ErrDateInPast`).
     - Refuses shortening departure so that any night with a live (non-reversed) posted folio line would be removed (`ErrPostedNightImmutable`).
     - Checks `IsUnitFreeExcludingStay` for the target unit and date range (rejecting overlaps with other live stays and open unit blocks).
     - Checks unit type max occupancy and rate plan linkage if moving to another unit type.
     - Enforces rate restrictions when dates change unless actor holds `rates.override-restrictions` and provides a reason.
     - Keeps existing nights' booked prices intact (updating `unit_id` if unit changed), deletes removed unposted `stay_nights`, and prices newly added nights through `QuoteStay`. Never edits or deletes posted `folio_lines`.
     - Writes `LogActivity` (`reservation.timeline_updated`).
4. **Daily Operations Lists (`GET /p/{code}/operations`, `reservations.view`):**
   - Server-driven tabs via `?tab=arrivals|departures|in_house` and `?date=YYYY-MM-DD` (default `prop.BusinessDate`).
   - **Arrivals**: confirmed and checked-in stays arriving on `date` (plus overdue confirmed arrivals from earlier dates when viewing business date).
   - **Departures**: checked-in and checked-out stays departing on `date` (plus overdue checked-in departures from earlier dates when viewing business date).
   - **In-house**: currently checked-in stays active on `date`.
   - Includes quick Check-in / Check-out actions (respecting `reservations.manage`) and links to stay detail, folio, and registration card.

### Part 2: Cleaning Turnovers (19)

1. **Automatic & Manual Turnover Creation:**
   - Checking out a stay (`TransitionStayStatus` → `checked_out`) marks the unit `housekeeping_status = 'dirty'` and creates an idempotent `cleaning_tasks` row (`trigger_source = 'departure'`, key `checkout:{stay_id}`). If another confirmed stay arrives at the same unit on the same business date, `is_priority` is set to `true`.
   - Night audit `runMarkUnitsDirtyStep` marks occupied units `dirty` and creates idempotent turnover tasks (`trigger_source = 'night_audit'`, key `audit:{unit_id}:{next_date}`) for stays departing on the upcoming business date (and occupied units marked dirty).
   - Staff with `cleaning.assign` can create manual turnover tasks (`POST /p/{code}/cleaning/tasks`).
2. **Board & Cleaner's Own Task List (`GET /p/{code}/cleaning`, `cleaning.view`):**
   - Shows all cleaning tasks for the open business date (plus unfinished tasks from earlier dates) alongside unit status, stay context (departing / arriving / in-house / vacant), assigned cleaner, start/finish times, priority, maintenance flag, and remark.
   - Cleaners can toggle **My tasks** (`?mine=1`, default filter highlight for roles without `cleaning.assign`) vs all tasks, and filter by status/priority in the browser.
   - `PropertyLandingPath` routes users with `cleaning.view` (and without `reservations.view`) directly to `/p/{code}/cleaning`.
3. **Status Transitions, Timing, Assignment, Remarks, Maintenance:**
   - Start cleaning (`POST /p/{code}/cleaning/tasks/{task}/start`, `cleaning.update`): refuses blocked units (`out_of_service`) or already-in-progress tasks; sets `status = 'in_progress'`, `started_at = now`, assigns actor if unassigned.
   - Update status (`PUT /p/{code}/cleaning/tasks/{task}/status`, `cleaning.update`, plus `cleaning.inspect` required for `inspected`):
     - Legal transitions: `pending` → `in_progress` | `clean`; `in_progress` → `clean` | `pending`; `clean` → `inspected` | `pending`; `inspected` → `pending`.
     - Syncs `units.housekeeping_status` (`pending`/`in_progress` → `dirty`, `clean` → `clean`, `inspected` → `inspected`).
     - Marking `clean` sets `finished_at` if unset; marking `inspected` sets `inspected_at` and `inspected_by`.
   - Assign / priority / maintenance dismiss (`PUT /p/{code}/cleaning/tasks/{task}/assignment`, `cleaning.assign`): assigns cleaner (must be an active member of the property) and queues `CleaningTaskAssigned` notification; toggles `is_priority`; dismisses `needs_maintenance`.
   - Remark & raise maintenance (`PUT /p/{code}/cleaning/tasks/{task}/notes`, `cleaning.update`): saves remark (max 500 chars) and/or raises `needs_maintenance = true` (which queues `UnitNeedsMaintenance` to staff with `units.block`).
   - All writes call `LogActivity`.

### Part 3: Guest Emails and Core Notifications (04)

1. **Guest Emails (queued via `go.laravel.com/mail`):**
   - Four core guest email types (`models.GuestEmailKind`):
     - `booking_confirmation`: queued automatically after `CreateStay` (when guest has email) and resendable on demand.
     - `pre_arrival`: pre-arrival reminder including a signed 7-day pre-check-in link; triggerable on demand and via scheduled command `stays:send-pre-arrival` (idempotent per stay via `mail_logs.idempotency_key = pre_arrival:{stay_id}`).
     - `check_in_details`: check-in instructions (unit name, check-in time, address, dates); queued when stay transitions to `checked_in` (or triggered on demand).
     - `receipt`: payment receipt / checkout summary (amount paid, receipt/reference number, stay dates, folio balance); queued on payment recording / check-out or triggered on demand.
   - Never sent synchronously in an HTTP request: always dispatched with `mail.To(...).Queue(ctx, ...)`.
   - Customizable per property in `property_guest_emails` (`GET /p/{code}/settings/emails`, `PUT /p/{code}/settings/emails/{kind}`, `DELETE /p/{code}/settings/emails/{kind}`, all `settings.manage`) with placeholder validation (`{guest_name}`, `{property_name}`, `{reference}`, `{unit_name}`, `{arrival_date}`, `{departure_date}`, `{amount}`).
   - Manual send endpoint: `POST /p/{code}/stays/{stay}/emails` (`reservations.manage`).
   - Every queued send writes a row to `mail_logs` and `LogActivity` with **no guest personal data** (no email address, guest name, phone, or document number).
   - Mail log viewer: `GET /p/{code}/settings/mail-log` (`settings.manage`).
   - Delivery status: `POST /api/webhooks/resend` verifies the Svix signature with `RESEND_WEBHOOK_SECRET`. Each logged email carries its `mail_logs.delivery_ref` as the `mail_log` tag. A status only moves forward (queued, sent, delivered, then bounced or complained), so late or repeated events change nothing. The bounce message is not stored.
2. **Staff Notifications (queued via `go.laravel.com/notification` + in-app inbox):**
   - Five core notification types (`models.NotificationType`):
     - `booking_created` → active property staff with `reservations.manage` (excluding actor)
     - `cleaning_assigned` → assigned cleaner (excluding actor)
     - `unit_needs_maintenance` → active property staff with `units.block` (excluding actor)
     - `pre_check_in_completed` → active property staff with `reservations.view`
     - `night_audit_completed` → active property staff with `night-audit.run`
   - Preferences stored in `notification_preferences` (per property, user, type: `mail_enabled`, `in_app_enabled`, default both true).
   - Delivered via `notification.Queue(ctx, ...)` for opted-in mail recipients and inserted into `staff_notifications` for opted-in in-app recipients.
   - Staff inbox & preferences:
     - `GET /p/{code}/notifications` (`notifications.view`)
     - `POST /p/{code}/notifications/{notification}/read` (`notifications.view`)
     - `POST /p/{code}/notifications/read-all` (`notifications.view`)
     - `GET /p/{code}/settings/notifications` (`notifications.view`)
     - `PUT /p/{code}/settings/notifications` (`notifications.view`)

### Part 4: Online Pre-Check-In and Registration Cards (16)

1. **Signed Guest Links:**
   - Generated with `urls.TemporarySignedRoute(ctx, "guest.pre-check-in.show", 7*24*time.Hour, "code", prop.Code, "stay", stay.ID)`.
   - Validated on every guest route without requiring a staff session, with rate limiting (`ThrottlePerMinute(30)` on pages/forms, `ThrottlePerMinute(10)` on ID upload).
   - Sub-action URLs (save details, upload ID, view/sign registration card) are signed using `urls.TemporarySignedRouteUntil` with the exact expiry timestamp from the incoming link so a guest cannot extend expiry.
   - Specific, actionable error messages on invalid/expired/inactive links rendered in bare `Guest/Error.tsx` (no staff chrome):
     - Expired: *"This link expired. Ask your host for a new pre-check-in link."*
     - Invalid/tampered signature: *"This link is not valid. Ask your host to send your pre-check-in link again."*
     - Cancelled/no-show: *"This booking is no longer active. Contact your host if you think this is a mistake."*
     - Checked out: *"This stay has already ended. Contact your host if you need a copy of your receipt."*
     - Not found: *"We could not find this booking. Check your link or ask your host for a new one."*
2. **Pre-Check-In Flow (`GET/POST /guest/{code}/stays/{stay}/pre-check-in`, `POST .../documents`):**
   - Displays only that stay's summary (property name, dates, unit type, check-in/out time) and that stay's primary guest fields. Never exposes other stays, staff notes, VIP/blacklist status, or decrypted ID numbers.
   - Guest updates allowed profile fields (`name`, `email`, `phone`, `nationality_code`, `date_of_birth`, `address_line1`, `city`, `country_code`) plus stay-scoped registration card fields (`vehicle_plate`, `expected_arrival_time`, `remarks`).
   - Guest ID upload validates file bytes (JPEG/PNG/WebP/PDF, max 10 MB) and calls `actions.AddIdentityDocument` directly (same MyKad 12-digit / min-4-char rules, `go.laravel.com/crypt` encryption, blind index, private storage `private/id-docs/...`, zero document numbers in logs), then links `identity_document_id` on the draft registration card.
3. **Registration Card & Signing (`GET /guest/{code}/stays/{stay}/registration-card`, `POST .../sign`):**
   - Renders property house rules / terms (`registration_card_terms` + `registration_card_term_items`) and visible stay/guest summary.
   - Signing requires every checklist item ticked, a signer name, and a drawn PNG signature (or typed acknowledgement fallback when drawn signature is provided as PNG bytes stored on private storage `private/signatures/...`, never base64 in a DB text column).
   - Freezes an immutable JSONB `snapshot` (stay summary, masked ID, guest fields, terms text, ticked checklist items, signer name, timestamp), transitions status `draft` → `signed`, issues sequential number `REG-{CODE}-00001` via `nextPropertySequence`, logs `registration_card.signed`, and queues `pre_check_in_completed` staff notification.
   - Signed cards are immutable; staff with `registration-card.void` can void a card with a required reason (`POST /p/{code}/stays/{stay}/registration-cards/{card}/void`), allowing a fresh draft.
4. **Staff Registration Card & Terms Management:**
   - `GET /p/{code}/stays/{stay}/registration-card` (`registration-card.view`): view draft/signed card, frozen snapshot, masked ID, generate/send pre-check-in link, void card.
   - `POST /p/{code}/stays/{stay}/pre-check-in-link` (`registration-card.send-link`): generates signed 7-day link and optionally queues the pre-arrival/pre-check-in email.
   - `GET /p/{code}/settings/registration-card` & `PUT /p/{code}/settings/registration-card` (`settings.manage`): edit property house rules title, body, and checklist items.

## Rules

- Every new staff route enforces `RequirePermission` and property scoping (`403` without permission, `404` for another property's IDs).
- New permissions added to `models/role.go`, default roles, and migration `2026_12_04_000022_grant_phase_3a_permissions`:
  - `cleaning.view`, `cleaning.update`, `cleaning.assign`, `cleaning.inspect`
  - `notifications.view`
  - `registration-card.view`, `registration-card.send-link`, `registration-card.void`
- Timeline moves/extensions lock stay and unit type(s) inside one transaction, reprice added nights via `QuoteStay` (`numeric.Decimal`, `Round(2)`), and never edit posted `folio_lines`.
- Automatic cleaning task creation uses unique `idempotency_key` per property (`checkout:{stay_id}`, `audit:{unit_id}:{date}`).
- All emails are queued via `go.laravel.com/mail` / `go.laravel.com/notification` — never sent synchronously in requests. Zero guest PII in `mail_logs`, `activity_logs`, or log lines.
- Guest ID uploads reuse `actions.AddIdentityDocument`; signatures store PNG bytes on private storage (`private/signatures/...`).
- JSONB is used only for `registration_cards.snapshot` (frozen issued document), matching `AGENTS.md`.

## Data

Migrations `000022`–`000026`:
- `2026_12_04_000022_grant_phase_3a_permissions`: backfills Phase 3a permissions onto existing default roles (`manager`, `operations`, `cleaning`, `finance`).
- `2026_12_04_000023_create_cleaning_tasks_table`: `cleaning_tasks` (property scoped, unit FK, optional stay FK, unique `(property_id, idempotency_key)` when non-null, status, priority, assignee, timestamps, remarks, maintenance flag).
- `2026_12_04_000024_create_notifications_and_mail_logs_tables`: `property_guest_emails`, `mail_logs` (no guest PII, optional unique `(property_id, idempotency_key)`), `notification_preferences`, `staff_notifications`.
- `2026_12_04_000025_create_registration_cards_tables`: `registration_card_terms`, `registration_card_term_items`, `registration_cards` (partial unique `(stay_id, guest_id) WHERE status <> 'void'`, `snapshot jsonb`), plus default terms backfill for existing properties.

## Pages and routes

### Staff pages (Inertia)
- `Dashboard/Show.tsx` — `GET /p/{code}/dashboard` (`reservations.view`)
- `Calendar/Index.tsx` — `GET /p/{code}/calendar` (`reservations.view`)
- `Operations/Index.tsx` — `GET /p/{code}/operations` (`reservations.view`)
- `Cleaning/Index.tsx` — `GET /p/{code}/cleaning` (`cleaning.view`)
- `Notifications/Index.tsx` — `GET /p/{code}/notifications` (`notifications.view`)
- `Settings/Notifications.tsx` — `GET /p/{code}/settings/notifications` (`notifications.view`)
- `Settings/Emails.tsx` — `GET /p/{code}/settings/emails` (`settings.manage`)
- `Settings/MailLog.tsx` — `GET /p/{code}/settings/mail-log` (`settings.manage`)
- `Settings/RegistrationCard.tsx` — `GET /p/{code}/settings/registration-card` (`settings.manage`)
- `Stays/RegistrationCard.tsx` — `GET /p/{code}/stays/{stay}/registration-card` (`registration-card.view`)

### Guest pages (Inertia, bare `GuestLayout`, signed expiring links, rate-limited, no staff session)
- `Guest/PreCheckIn.tsx` — `GET /guest/{code}/stays/{stay}/pre-check-in`
- `Guest/RegistrationCard.tsx` — `GET /guest/{code}/stays/{stay}/registration-card`
- `Guest/Error.tsx` — rendered on expired/invalid/inactive signed guest links

## Tests

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `tests/feature/operations_dashboard_and_calendar_test.go` | `DashboardTest`, `DashboardTodoTest`, `StayViewQueryTest`, `StayViewTimelineTest`, `FrontDeskRoomMoveTest`, `FrontDeskStayDatesTest`, `FrontDeskMoveStayTest` | Dashboard tiles/todo/audit alert, calendar window/bars/blocks/occupancy, daily operations tabs (arrivals/departures/in-house), timeline preview/move/extend/shorten, availability conflict refusal, repricing via `QuoteStay` without mutating posted folio lines, restriction override, 403/404 |
| `tests/feature/cleaning_turnovers_test.go` | `HousekeepingBoardTest`, `RoomStatusTest`, `RoomCleaningTest`, `HousekeepingNotificationsTest` | Checkout creates idempotent turnover task (priority on same-day arrival), night audit creates turnover tasks, cleaner lands on `/cleaning`, my-tasks view, start/clean/inspect transitions & unit status sync, blocked unit refusal, remark & maintenance flag, 403/404 |
| `tests/feature/emails_and_notifications_test.go` | `NotificationTypesTest`, `NotificationPreferencesTest`, `MailLogTest`, `GuestEmailSettingsTest`, `NotificationInboxTest` | Queued booking confirmation, pre-arrival (manual + scheduled idempotent), check-in details, receipt via `mailtest`; no guest PII in `mail_logs`/`activity_logs`; custom email templates & unknown placeholder refusal; staff notifications via `notificationtest` & in-app inbox; preferences opt-out; 403/404 |
| `tests/feature/pre_check_in_and_registration_test.go` | `RegistrationCardTest`, `RegistrationCardSigningTest`, `RegistrationTermsTest` | Signed link expiry/tamper/cancelled specific guest errors, no staff session required, rate limiting, guest details update scoped to stay, guest ID upload encrypted & private storage with no document number logged, registration card signing freezes snapshot & notifies staff, staff view/void & terms settings, 403/404 |

## Open questions

None (all autonomous decisions for Phase 3a are recorded in [decisions.md](../decisions.md)).
