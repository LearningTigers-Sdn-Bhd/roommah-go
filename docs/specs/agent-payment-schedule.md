# Agent payment schedule and reminders (6b)

**Scope:** Port (from [features.md](../features.md))
**Status:** Done

## Open questions

None.

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs: `docs/15-city-ledger/06-agent-payment-schedule.md`
- Code (read for behaviour only):
  - `app/Actions/CityLedger/SaveAgentPaymentTerms.php`
  - `app/Actions/CityLedger/SendAgentPaymentReminders.php`
  - `app/Actions/Reservations/SetReservationPaymentSchedule.php`
  - `app/Services/Reservations/AgentPaymentSchedule.php`
  - `app/Services/Reservations/AgentBill.php`
  - `app/Services/Reports/AgentPaymentsReport.php`
  - `app/Notifications/AgentPaymentReminder.php`
- Tests (the expected results):
  - `tests/Feature/CityLedger/AgentPaymentScheduleTest.php`
  - `tests/Feature/CityLedger/AgentPaymentRemindersTest.php`
  - `tests/Feature/Reservations/AgentBillTest.php`

## What changes for short-term rentals

- **Already built in Phase 5 ([reservation-payment-schedules.md](reservation-payment-schedules.md)):**
  - `property_settings` columns (`agent_deposit_percent`, `agent_deposit_hours`, `agent_full_payment_days`) and `actions/core/agent_payment_terms.go` (`SaveAgentPaymentTerms`)
  - `companies` schedule override columns (`payment_schedule_enabled`, `agent_deposit_percent`, `agent_deposit_hours`, `agent_full_payment_days`)
  - `stay_groups` deadline columns (`deposit_percent`, `deposit_due_at`, `full_payment_due_at`) and `actions/ledger/payment_schedule*.go` (`ViewReservationPaymentSchedule`, deadline calculation)
  - `Settings/AgentPayments.tsx` and `/p/{code}/settings/agent-payments`
- **What 6b adds on top of Phase 5:**
  1. `AgentBill` breakdown for the agent’s and guest’s charges on the booking page and in reminder emails.
  2. `agent_payment_reminders` table, `SendAgentPaymentReminders` action, `AgentPaymentReminder` email, and a queued job scheduled every 15 minutes (`agent-payments:send-reminders`).
  3. **Reports › Finance › Agent payments due** report (`AgentPaymentsReport`) with **Release units** action (cancels overdue bookings via Roommah's cancellation dialog — never auto-cancels).
  4. Moves company-level schedule configuration cleanly into the Company › Credit tab (built in 6a), leaving `Settings › Agent payments` focused on property defaults.
- **Domain terminology:** Uses "unit" instead of "room" and "property" instead of "resort". Bookings with a company always have a `stay_groups` header in Roommah, so `agent_payment_reminders` references `stay_group_id`.
- **Clashes with `AGENTS.md`:**
  - **PII-free `mail_logs` (Decisions 31 & 73):** Estatell sends `Notification::route('mail', $emails)` and logs recipient details in mail history. Roommah's `mail_logs` must never store raw agent emails or guest names; only metadata (property ID, mail kind, stay group ID, status).
  - **No stored amounts:** Deadlines are stored once on `stay_groups`; stage amounts, paid totals, and statuses (`Paid`, `Due`, `Overdue`, `Proof received` once 6g lands) are always calculated live from the ledger (`folios`, `folio_lines`, scheduled `stay_nights`, `stay_add_ons`, taxes, discounts).

## Dependencies and Roommah files touched

- **Depends on:** Phase 5 (`reservation-payment-schedules.md`, `folio-routing.md`), 6a (`city-ledger-companies.md` for `pays_collected_taxes` and Company Credit tab). Active portal login recipients integrate with `company_users` once 6g lands (before 6g, reminders send to `companies.contact_email`).
- **Touches:**
  - `database/migrations/` (create `agent_payment_reminders` table) and `database/migrations/migrations.go`
  - `models/agent_payment_reminder.go`
  - `actions/ledger/agent_bill.go` (layer 2: breakdown of agent-paid vs guest-paid charges)
  - `actions/ledger/agent_payment_reminders.go` (or `actions/cityledger/` layer 3 once `company_users` exists)
  - `actions/reports/agent_payments.go` (layer 3)
  - `jobs/agent_payment_reminders.go` and `mails/agent_payment_reminder.go`
  - `commands/schedule.go` and `commands/agent_payment_reminders.go`
  - `handlers/reports/agentpayments/`, `handlers/stays/` (expose `agentBill` on stay/group detail)
  - `routes/reports.go`
  - `resources/js/pages/Reports/AgentPayments.tsx`, `resources/js/pages/Settings/AgentPayments.tsx` (remove temporary Phase 5 inline company forms once 6a Companies page replaces them)

## Behaviour

1. **Property & company terms:** Property defaults (`50%`, `72 hours`, `30 days`) live on **Settings › Agent payments** (`settings.manage`). Per-company overrides (`payment_schedule_enabled` + nullable percent/hours/days) live on **Company › Credit** (`company.manage`) when Pay at check-out is selected.
2. **Schedule qualification:** Applies to desk and portal bookings whose company has `direct_bill_enabled = false` and `payment_schedule_enabled = true`. Never applies to channel bookings. Once deadlines are written to `stay_groups`, later changes to property or company terms do not alter existing deadlines. Switching the company to direct billing or turning `payment_schedule_enabled` off hides the schedule and stops reminders; switching back resumes them.
3. **Agent bill breakdown:** Splits posted and scheduled charges into two columns — **Agent pays** (items landing on a folio with `payer_company_id IS NOT NULL`) and **Guest pays at the property** (unit folio or unassigned). Room nights collapse into one line; reversals cancel their original line; `pays_collected_taxes` routes collected-at-check-in taxes (such as tourism tax) to the agent.
4. **Automated reminders (`agent-payments:send-reminders`, every 15 minutes):**
   - Scans open agent bookings (`stay_groups.deposit_due_at IS NOT NULL`, company has `payment_schedule_enabled = true` and `direct_bill_enabled = false`, and either has active units (`confirmed`/`checked_in`) or is `completed` with an Open company folio).
   - Sends up to one email per `(stay_group_id, stage, kind)`:
     - `all:schedule` — first run after booking unless already paid in full.
     - `{deposit|balance|full}:reminder` — when the first unpaid stage is due within 24 hours (`now >= due_at - 24h` and not yet overdue).
     - `{deposit|balance|full}:overdue` — once `now > due_at` for the first unpaid stage.
   - Sends to `companies.contact_email`. If no email is available, skips without inserting a reminder row so the next run tries again. Phase 6g adds active company portal users and deduplicates the recipients.
   - Emails show local due times (`j M Y, H:i`), the stages, amount due and bill breakdown. Phase 6g adds the link to `/portal/{code}/bookings/{group_id}`.
5. **Agent payments due report (`reports.view`):**
   - Lists bookings still owing a stage, sorted overdue first then earliest `due_at` ascending.
   - Columns: Booking reference (link), Agent, Arrival, Stage, Amount due (missing amount to cover that stage), Due by, Status (`Overdue` / `Due`). Totals row sums Amount due.
   - Completed bookings remain on the report while a company folio is still Open (`stay_ended = true`, no **Release units** button); they leave once all company folios close.
   - Overdue rows with a confirmed unit show **Release units** for staff with `reservations.manage`. The dialog prefills the reason with `"Deposit {percent}% not paid by the due time"` (or the matching stage label). It applies the property cancellation policy and cancels all confirmed units in one transaction. Checked-in units stay. Late deposits never trigger automatic cancellation.

## Decisions made

- **Release units (Decision 87).** Use the existing staff cancellation action for every confirmed unit in one transaction. Apply the configured cancellation fee. The reference test uses a fixed RM0.00 fee.
- **Reminder links (Decision 88).** Send to the company contact now. Phase 6g adds the booking link and portal login recipients.
- **Reminder delivery.** Queue the scan of live properties from the scheduled command. The worker claims and sends each message together so a mail error rolls the claim back. The reminder table records PII-free email metadata by booking group. The current `mail_logs` table is designed for staff and guest mail.
- **Report and dialog.** Render a booking-specific release dialog using Roommah’s shared dialog components. Only staff who can view reservations get links to the bookings. The report and downloads cover all open payment stages and use the property business date as the export date.
- **Channel bookings.** Use the persisted channel revision to identify an imported booking when staff link it to a company. An OTA label on a manually entered booking does not mark it as a channel import.
- **Bill labels.** Roommah groups nightly room revenue under “Unit nights”. The projection uses the same routing and collected-tax rules as posting.

## Rules

Exact reference numbers from `AgentPaymentScheduleTest.php` and `AgentPaymentRemindersTest.php`:

- **Deadlines (Asia/Kuala_Lumpur, check-in 15:00, terms 50% / 72h / 30d):**
  - Booked `2026-10-14 12:00 UTC` (20:00 MYT) for `2026-12-20`: deposit `50%` due `2026-10-17T12:00:00Z` (20:00 MYT), full payment due `2026-11-20 23:59 MYT`.
  - Booked `2026-10-14 12:00 UTC` for `2026-11-03`: one stage (`deposit_percent = 100`, `full_payment_due_at = null`), due `2026-10-17T12:00:00Z`.
  - Booked `2026-10-14 12:00 UTC` for `2026-10-15`: deposit clipped to arrival check-in `2026-10-15 15:00 MYT`.
  - Booked `2026-10-14 12:00 UTC` for `2026-10-14`: minimum 30-minute hold -> `2026-10-14T12:30:00Z`.
- **Stage math:** RM `1,000.00` total at `50%` -> Deposit RM `500.00`, Balance RM `500.00` (deposit rounds up to the nearest sen via ceiling). With RM `300.00` paid on company folio, `amount_due` for Deposit is RM `200.00`. With RM `500.00` paid on `2026-11-25`, Deposit is `paid`, Balance is `overdue`.
- **Reminder sequence:** Booking created `2026-10-14 12:00 UTC` (deposit due `2026-10-17 12:00 UTC`):
  - `2026-10-14 12:15 UTC`: sends 1 (`all:schedule`).
  - `2026-10-15 12:15 UTC`: sends 0.
  - `2026-10-16 13:00 UTC` (within 24h): sends 1 (`deposit:reminder`).
  - `2026-10-17 13:00 UTC` (past due): sends 1 (`deposit:overdue`, `amountDue = 500.00`).
  - `2026-10-18 13:00 UTC`: sends 0.
  - Post-checkout with closed Master folio: sends 0; with Open Master folio on `2026-10-18 12:15 UTC` (never emailed before): sends 2 (`all:schedule`, `deposit:overdue`).
- **Validation:** `agent_deposit_percent` `1..100`, `agent_deposit_hours` `1..8760`, `agent_full_payment_days` `1..365`.

## Data

### Table: `agent_payment_reminders`

| Column | Type | Constraints |
| --- | --- | --- |
| `id` | `bigint` | primary key, identity |
| `property_id` | `bigint` | `not null references properties(id)` |
| `stay_group_id` | `bigint` | `not null`, composite FK `(property_id, stay_group_id) references stay_groups(property_id, id)` |
| `stage` | `varchar(16)` | `not null check (stage in ('all', 'deposit', 'balance', 'full'))` |
| `kind` | `varchar(16)` | `not null check (kind in ('schedule', 'reminder', 'overdue'))` |
| `sent_at` | `timestamptz` | `not null` |
| `created_at` | `timestamptz` | `not null default now()` |

- **Idempotency:** `UNIQUE (stay_group_id, stage, kind)` guarantees each reminder sends at most once.
- **Immutability:** Append-only log; rows are never updated or deleted.

### Enums

- `AgentReminderStage`: `all`, `deposit`, `balance`, `full`.
- `AgentReminderKind`: `schedule`, `reminder`, `overdue`.

## Pages and routes

| Page | Route | Permission |
| --- | --- | --- |
| Agent payment settings | `GET/PUT /p/{code}/settings/agent-payments` (existing) | `settings.manage` |
| Agent payments due report | `GET /p/{code}/reports/agent-payments` | `reports.view` |
| Release overdue units | `POST /p/{code}/reports/agent-payments/{group}/releases` | `reports.view`, `reservations.manage` |
| Agent payments due CSV/PDF | `GET /p/{code}/reports/agent-payments.{csv\|pdf}` | `reports.view` |

Estatell React references: `resources/js/pages/reports/agent-payments.tsx`, `resources/js/components/reservations/agent-bill-card.tsx`.

## Tests

| Roommah test (`tests/feature/ledger/` & `tests/feature/reports/`) | Estatell test | Case |
| --- | --- | --- |
| `TestAgentPaymentsReportOrderingAndRelease` | `AgentPaymentScheduleTest.php` | Overdue first then due time; completed stays remain while Master folio open and leave on close; direct billing leaves report; Release units cancels booking |
| `TestAgentBillBreakdown` | `AgentBillTest.php` | Splits company-folio vs guest-folio charges, respects `pays_collected_taxes` and routing rules |
| `TestSendAgentPaymentRemindersLifecycle` | `AgentPaymentRemindersTest.php` | Exact timestamps `all:schedule`, `deposit:reminder`, `deposit:overdue`, RM 500.00 due, property time zone and bill breakdown |
| `TestAgentRemindersRecipientsAndGuards` | `AgentPaymentRemindersTest.php` | Company contact and retry when no email, skips cancelled / direct-bill / schedule-off / closed Master folio |
| `TestAgentScheduleSkipsImportedChannelBooking` | `AgentPaymentScheduleTest.php` | Linking an imported stay to a company leaves its deadlines empty |
| `TestAgentReminderAdvancesToBalanceAfterDeposit` | `AgentPaymentScheduleTest.php` | RM 500.00 paid covers the deposit and the next overdue stage is the RM 500.00 balance |
