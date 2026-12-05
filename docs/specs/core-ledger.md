# Phase 0: Spike (listing to booking to payment to folio)

**Scope:** Core (spike across modules 02, 05, 08, 10, 12, 13, 14 in [features.md](../features.md))
**Status:** Done

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs:
  - `docs/02-property/01-properties.md` (property code, tenant scope)
  - `docs/05-rooms/01-room-types.md`, `docs/05-rooms/02-rooms-and-groups.md` (inventory shape)
  - `docs/06-catalogues/03-taxes.md` (tax calculation rules: exclusive, inclusive, flat, rounding)
  - `docs/08-rates/01-rate-plans.md` (rate plan structure)
  - `docs/10-availability/01-availability-service.md` (live availability from `unit_nights`)
  - `docs/12-reservations/01-reservation-shape.md`, `docs/12-reservations/05-booking-form.md` (stays, per-night rows, status transitions)
  - `docs/13-folio/01-folios-and-lines.md`, `docs/13-folio/02-posting-charges.md`, `docs/13-folio/05-folio-page.md`, `docs/13-folio/09-folio-test-cases.md` (immutable ledger, idempotent postings, scheduled vs posted rows, balance vs projected total)
  - `docs/14-payments/01-payments-and-refunds.md` (manual cash payments, receipts, idempotency, balance settlement)
- Code (read for behaviour only):
  - `resources/js/components/pms/folio/folio-rows-table.tsx` (adapted for Inertia v3 + Base UI in Roommah)
- Tests (the expected results):
  - `tests/Feature/Folio/FolioLedgerTest.php` (signed balance, reversal, duplicate idempotency key rejection, DB trigger immutability, folio status transitions)
  - `tests/Feature/Folio/PostRoomChargesTest.php` (nightly charge + 8% Service Tax, idempotent rerun, unpostable/closed refusals)
  - `tests/Feature/Payments/PaymentTest.php` (lazy folio creation on deposit, cash payment line, receipt number, received_on validation, payment line reversal refusal)
  - `tests/Feature/Folio/FolioTabTest.php` (not-started folio with scheduled nights, balance vs projected total, posted vs scheduled row transitions)

## What changes for short-term rentals

- Domain terms are **unit** and **unit type** (replacing room and room type).
- Phase 0 models one unit per booking as `stays` + `stay_nights` (matching the glossary in `docs/overview.md`). Multi-unit group reservations arrive in Phase 2.
- Payment is manual/cash only (no gateway, no card surcharges, no city ledger).
- The spike uses one property (`RM1101`), one unit type, two units (`A-101`, `A-102`), one rate plan, and one tax preset (Malaysia 8% exclusive Service Tax) to prove Laravel for Go end to end before Phase 1.

## Behaviour

An authenticated staff user assigned to a property can:

1. Sign in at `/login` and sign out via `POST /logout`. Guests are redirected to `/login`. Accessing another property's `/p/{code}/...` URL returns `404`.
2. View the property's stays list at `/p/{code}/stays`, showing its unit type, two units, rate plan, and current stays.
3. Open `/p/{code}/stays/create` and book a stay by choosing a unit type, unit (optional — auto-picks the first free unit if blank), rate plan, arrival/departure dates, adult count, and guest details. The server verifies availability and snapshots nightly rates into `stay_nights`.
4. Open `/p/{code}/stays/{stay}/folio` to view the folio:
   - Before any posting, the folio is in "not started" state with `balance: null`, showing scheduled nights (with live tax) and `projectedTotal`.
   - Clicking **Post night charge** posts the next unposted night (with tax children) using idempotency key `night:{stay_night_id}`. Re-posting the same night is a no-op replay.
   - Clicking **Record cash payment** opens a dialog, validates the amount and `received_on <= business_date`, creates the folio if not started yet, issues a sequential receipt number, and posts a negative payment ledger line with key `payment:{uuid}`.
   - Reversing a posted charge line posts opposite-sign reversal lines for the charge and its tax children (`reverse:{line_id}`), refusing payment lines, child lines, and already-reversed lines.
   - Closing an open folio requires `balance == 0.00`; reopening a closed folio returns it to `open`.

## Rules

- **Property scope:** every query filters by `property_id`; cross-property routes return `404`.
- **Availability:** active stays (`confirmed`, `checked_in`, `checked_out`) hold their `stay_nights` for `[arrival_date, departure_date)`. A unit cannot be double-booked on any overlapping night. Cancelled stays release their nights.
- **Money arithmetic:** exact `numeric.Decimal`, rounded half away from zero (`Round(2)`).
  - Exclusive 8% Service Tax on RM 300.00 night = RM 24.00 tax, RM 324.00 gross (2 nights = RM 648.00).
  - Exclusive 8% Service Tax on RM 250.00 night = RM 20.00 tax, RM 270.00 gross (matches Estatell `PostRoomChargesTest`).
  - Inclusive 8% tax on RM 108.00 = RM 100.00 net + RM 8.00 tax (gross unchanged).
  - Flat RM 10.00 tax × quantity 2 = RM 20.00.
- **Immutable ledger:** `folio_lines` has a PostgreSQL `BEFORE UPDATE OR DELETE` trigger that raises `'folio_lines is an immutable ledger'`.
- **Signed ledger & balance:** charges and taxes are positive (`+`), payments are negative (`-`), reversals have opposite sign. `balance = SUM(folio_lines.amount)` for posted lines only; never stored. `projectedTotal = balance + sum(scheduled nights + live taxes)`.
- **Idempotency:** unique `folio_lines.idempotency_key`:
  - Night charge: `night:{stay_night_id}`, tax child: `night:{stay_night_id}:tax:{tax_id}`
  - Cash payment: `payment:{uuid}`
  - Reversal: `reverse:{line_id}`
- **Status transitions:**
  - `StayStatus`: `confirmed` → `checked_in`, `cancelled`; `checked_in` → `checked_out`; `cancelled` → `confirmed`.
  - `FolioStatus`: `open` → `closed`, `voided`; `closed` → `open`; `voided` → none.
- **Dates:** `posting_date` is always the property's current `business_date`. `service_date <= posting_date` (CHECK). `payments.received_on <= business_date`.
- **Closure:** `CloseFolio` refuses non-open folios (`folio_not_open`) and non-zero balances (`balance_not_zero`). Closed folios refuse postings, reversals, and payments (`folio_not_open`).

## Data

| Table | Key columns | Architecture rules |
| --- | --- | --- |
| `properties` | `id`, `code` (unique, `^[A-Z]{2}[0-9]{4,}$`), `name`, `currency` (`MYR`), `business_date` | Tenant root, single currency per property |
| `users` | adds nullable `property_id` FK `properties` | Scopes staff to a property |
| `unit_types` | `id`, `property_id`, `name`, `max_adults`, `base_occupancy`, `archived_at` | Property-scoped, soft-archived |
| `units` | `id`, `property_id`, `unit_type_id`, `name`, `status` | Property-scoped, typed enum |
| `rate_plans` | `id`, `property_id`, `unit_type_id`, `name`, `nightly_rate` `decimal(12,2)`, `active` | Property-scoped, decimal money |
| `taxes` | `id`, `property_id`, `name`, `code`, `rate_type`, `rate` `decimal(8,2)`, `is_inclusive`, `enabled` | Property-scoped, typed enum, decimal rate |
| `guests` | `id`, `property_id`, `name`, `email`, `phone` | Store data once |
| `stays` | `id`, `property_id`, `reference`, `guest_id`, `unit_type_id`, `unit_id`, `rate_plan_id`, `arrival_date`, `departure_date`, `adults`, `status`, `notes`, `created_by` | Property-scoped, typed enum, FK to guest & unit |
| `stay_nights` | `id`, `stay_id`, `date`, `unit_id`, `rate_plan_id`, `base_amount`, `amount` | Unique `(stay_id, date)`, server-quoted decimal snapshot |
| `folios` | `id`, `property_id`, `stay_id`, `number`, `status`, `closed_at`, `closed_by` | Partial unique active folio per stay, typed enum |
| `folio_lines` | `id`, `folio_id`, `kind`, `description`, `quantity`, `unit_amount`, `amount`, `posting_date`, `service_date`, `source_type`, `source_id`, `parent_line_id`, `reversal_of_id`, `idempotency_key`, `user_id`, `created_at` | Immutable trigger, unique `idempotency_key`, CHECK `service_date <= posting_date`, no `updated_at` |
| `payments` | `id`, `property_id`, `folio_id`, `method`, `purpose`, `status`, `amount`, `reference`, `notes`, `received_on`, `receipt_number`, `folio_line_id`, `received_by`, `received_at` | CHECK `amount > 0`, CHECK `method = 'cash'`, unique `folio_line_id`, unique `(property_id, receipt_number)` |

## Pages and routes

| Method & URL | Route name | Handler | Inertia page |
| --- | --- | --- | --- |
| `GET /login` | `login` | `sessions.Create` | `Auth/Login` |
| `POST /login` | `login.store` | `sessions.Store` | redirect |
| `POST /logout` | `logout` | `sessions.Destroy` | redirect |
| `GET /p/{code}/stays` | `stays.index` | `stays.Index` | `Stays/Index` |
| `GET /p/{code}/stays/create` | `stays.create` | `stays.Create` | `Stays/Create` |
| `POST /p/{code}/stays` | `stays.store` | `stays.Store` | redirect to `stays.folio` |
| `GET /p/{code}/stays/{stay}/folio` | `stays.folio` | `folios.Show` | `Stays/Folio` |
| `POST /p/{code}/stays/{stay}/night-charges` | `stays.night-charges.store` | `nightcharges.Store` | redirect back |
| `POST /p/{code}/stays/{stay}/payments` | `stays.payments.store` | `payments.Store` | redirect back |
| `POST /p/{code}/stays/{stay}/folio-lines/{line}/reversals` | `stays.folio-lines.reversals.store` | `linereversals.Store` | redirect back |
| `POST /p/{code}/stays/{stay}/folio-closures` | `stays.folio-closures.store` | `folioclosures.Store` | redirect back |
| `DELETE /p/{code}/stays/{stay}/folio-closures` | `stays.folio-closures.destroy` | `folioclosures.Destroy` | redirect back |
| `POST /p/{code}/business-date` | `business-date.store` | `businessdates.Store` | redirect back |

**Ported Estatell React UI:** `resources/js/components/pms/folio/folio-rows-table.tsx` is adapted from Estatell's `resources/js/components/pms/folio/folio-rows-table.tsx` (preserving Posted vs collapsible Scheduled sections, `Clock`/`Ban`/`Undo2`/`RotateCcw` row markers with Base UI tooltips, row tints, struck-through reversed rows, indented tax children, and `tabular-nums` money columns) to verify Inertia v3 + Base UI + Tailwind v4 compatibility.

## Tests

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `tests/feature/folio_ledger_test.go` | `tests/Feature/Folio/FolioLedgerTest.php` | Signed balance (`250.00 - 100.00 = 150.00`, reversal to `-100.00`), duplicate `idempotency_key` rejection, Postgres trigger refuses UPDATE/DELETE, `FolioStatus` transitions |
| `tests/feature/tax_calculator_test.go` | `tests/Feature/Folio/PostRoomChargesTest.php` | 8% exclusive Service Tax on RM 300.00 (`24.00`) and RM 250.00 (`20.00`), inclusive 8% on RM 108.00 (`100.00 + 8.00`), flat RM 10.00 × 2 (`20.00`), half-up rounding |
| `tests/feature/auth_test.go` | Estatell auth & `EnsurePropertyAccess` | Login, logout, guest redirect to `/login`, cross-property access returns `404` |
| `tests/feature/stays_test.go` | `tests/Feature/Reservations/CreateReservationTest.php`, `BookingFormTest.php` | Create stay via form, snapshot `stay_nights`, double-booking prevented, validation errors, cross-property `404` |
| `tests/feature/night_charges_test.go` | `tests/Feature/Folio/PostRoomChargesTest.php` | Post night charge + 8% tax, lazy folio creation, idempotent replay writes nothing, closed folio refusal |
| `tests/feature/payments_test.go` | `tests/Feature/Payments/PaymentTest.php` | Deposit creates folio with `-100.00` balance and receipt, `received_on` in future refused, duplicate UUID replays once, payment line reversal refused |
| `tests/feature/folio_test.go` | `tests/Feature/Folio/FolioTabTest.php`, `FolioCloseTest.php` | Not-started folio renders scheduled nights & projected total, posted nights move from scheduled to posted, reverse charge + tax child, close at `0.00` & reopen |
| `tests/feature/phase_0_journey_test.go` | `tests/Feature/Folio/FolioJourneysTest.php` | Full spike journey: login → create 2-night RM 300.00 stay → inspect scheduled folio (`648.00` projected) → post both nights (`648.00` balance) → take cash payment (`0.00` balance) → close folio |

## Open questions

None for Phase 0. Phase 1/2 open decisions remain tracked in `docs/decisions.md`.
