# Phase 2: Inventory and Bookings

**Scope:** Core (modules 05, 08, 10, 11, 12, 13, 14, 20 in [features.md](../features.md))
**Status:** Done

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- **05 Units, Unit Types, Groups, Blocks**
  - Docs: `docs/05-rooms/01-room-types.md`, `02-rooms-and-groups.md`, `04-room-blocks-and-statuses.md`
  - Tests: `tests/Feature/Rooms/RoomTypeTest.php`, `RoomGroupTest.php`, `RoomTest.php`, `tests/Feature/Availability/RoomBlockTest.php`
- **08 Rate Plans, Daily Rates, Calendar, LOS Discounts**
  - Docs: `docs/08-rates/01-rate-plans.md`, `02-daily-rates-and-restrictions.md`, `03-pricing-strategies.md`
  - Tests: `tests/Feature/Rates/RatePlanTest.php`, `RateTest.php`, `RateCalendarTest.php`, `RateQuoteServiceTest.php`, `tests/Feature/Reservations/StayDiscountTest.php`
- **10 Availability Service**
  - Docs: `docs/10-availability/01-availability-service.md`
  - Tests: `tests/Feature/Availability/AvailabilityServiceTest.php`, `FreeUnitsTest.php`
- **11 Guests, Identity Documents, Privacy**
  - Docs: `docs/11-guests/01-guest-profiles.md`, `02-identity-documents.md`, `04-privacy.md`
  - Tests: `tests/Feature/Guests/` (guest profile, identity documents, privacy/anonymization)
- **12 Reservations**
  - Docs: `docs/12-reservations/01-reservation-shape.md`, `05-booking-form.md`, `06-reservation-page.md`, `08-booking-summary.md`, `09-change-night-price.md`, `11-booking-sources.md`, `16-remarks.md`
  - Tests: `tests/Feature/Reservations/CreateReservationTest.php`, `BookingSourceTest.php`, `SaveReservationRemarksTest.php`, `ChangeNightPriceTest.php`, `AttachGuestTest.php`, `BookingSummaryTest.php`
- **13 Folio**
  - Docs: `docs/13-folio/01-folios-and-lines.md`, `02-posting-charges.md`, `05-folio-page.md`, `06-folio-invoice.md`, `09-folio-test-cases.md`
  - Tests: `tests/Feature/Folio/` (posting, reversals, void, reopen, invoice)
- **14 Payments, Refunds & Curlec**
  - Docs: `docs/14-payments/01-payments-and-refunds.md`, `docs/29-booking-engine/04-payment.md`
  - Tests: `tests/Feature/Payments/`, `tests/Feature/Support/CurlecSetup.php`
- **20 Business Dates & Automatic Nightly Posting**
  - Docs: `docs/20-night-audit/01-business-dates.md`, `03-audit-run.md`
  - Tests: `tests/Feature/NightAudit/`

## What changes for short-term rentals

- Domain terms stay **unit**, **unit type**, **unit group**, and **unit block** (replacing room/room type/room group/room block). Beds and day-use stay out of Phase 2 (both are marked `Decide` in `docs/features.md`).
- Reservations extend the Phase 0 `stays` and `stay_nights` tables in place (adding `short_code`, `booking_source_id`, `external_reference`, `stay_guests`, `stay_remarks`, occupancy/discount/override columns on `stay_nights`, and typed status transitions) so all Phase 0 journeys stay intact without duplicate tables.
- Permissions mirror Estatell with `units.*` in place of `rooms.*`. Post-login landing is role-aware so Cleaning staff (who hold `units.view` only) land on `/p/{code}/units` instead of receiving `403` on `/p/{code}/stays`.
- Curlec online payments sit behind a `services.CurlecGateway` interface (`CreateOrder`, `FetchPayment`, `Refund`) with one real HTTP implementation (`HTTPCurlecGateway` over `go.laravel.com/httpclient`). Base URL and keys come from `.env` (`CURLEC_BASE_URL`, `CURLEC_TEST_KEY_ID`, `CURLEC_TEST_KEY_SECRET`, `CURLEC_TEST_WEBHOOK_SECRET`). When keys are missing, online payments turn off gracefully (one startup warning, property settings banner, disabled Pay online button) without crashing. Webhooks verify HMAC-SHA256, store raw `gateway_events`, and dispatch `jobs.ProcessCurlecEvent`. Online refunds go through Curlec via `gateway_refunds` and post the folio refund line when confirmed by `refund.processed`.

## Behaviour

1. **Permissions & role-aware landing:**
   - Adds `units.block`, `rates.override-restrictions`, `guests.view`, `guests.manage`, `guests.view-documents`, `guests.blacklist`, `guests.anonymize`, `reservations.change-price`, `folio.print-voucher`, `folio.void`, `payment.refund-other-method`, and `night-audit.force` to `models/role.go` and backfills existing default roles.
   - Non-owners still cannot grant or assign permissions they do not hold (`ensureActorHolds`).
   - Post-login redirect and `GET /p/{code}` send each user to the first property page their role can view (`/stays` → `/units` → `/rates/calendar` → `/guests` → `/settings/property` → `/account/security`).
2. **Units, unit types, groups, and blocks (05):**
   - CRUD + archive/restore for unit types and units; CRUD + delete guard (no active units) for unit groups.
   - Changing a unit's type is refused if it has assigned `stay_nights` on or after the current business date. Archiving a unit automatically ends open current/upcoming blocks.
   - Unit blocks (`maintenance`, `owner_use`, `out_of_order`, `other` requiring notes) block inclusive nights `[starts_on, ends_on]` (< 365 nights, not in past), refuse overlaps with open blocks or active stay nights under a unit row lock, can be ended early (setting housekeeping status `dirty` or `clean`) or cancelled while upcoming.
3. **Rate plans, daily rates, restrictions, calendar, LOS discounts (08):**
   - Rate plans support `per_unit` and `per_guest` pricing bases, `extra_adult_amount`, `extra_child_amount`, `single_supplement`, multi-unit-type links (`rate_plan_unit_types`), archive guard (every active unit type keeps ≥ 1 active plan), and tiered length-of-stay discounts (`rate_plan_stay_discounts`, longest qualifying `min_nights` wins from `from_night` onward).
   - Daily rates store per-date `amount`, optional `rate_occupancy_prices`, and selling restrictions (`min_stay`, `max_stay`, `closed_to_arrival`, `closed_to_departure`, `stop_sell`). Bulk save and 12-month extend (copying last 7 priced days' prices + min/max stay, never stop-sell/CTA/CTD).
   - Rate calendar displays up to 62 days with prices, restrictions, live open/sold availability, and occupancy footer.
4. **Availability service (10):**
   - Extends `actions/availability.go` to exclude archived units, maintenance units, booked stay nights (`confirmed`, `checked_in`, `checked_out`), and open `unit_blocks` (`completed_at IS NULL`).
   - `UnitTypeAvailability` returns per-night `{total, blocked, booked, available}` and `AvailableForStay` returns the minimum across the stay.
5. **Guests, identity documents, privacy (11):**
   - Property-scoped guest directory with search (name/email/phone + exact blind-index ID match only with `guests.view-documents`), VIP, blacklist (requires reason), append-only notes.
   - Identity documents (`mykad`, `passport`, `other`): normalized uppercase alphanumeric (MyKad = 12 digits, default country `MY`), encrypted at rest with `go.laravel.com/crypt`, HMAC-SHA256 blind index, masked `•••• 1234` in page props, logged reveal & private scan download (`Cache-Control: no-store`, never public URLs, never logged in plaintext).
   - PDPA anonymization (`guests.anonymize`): replaces name with `Archived User #<id>`, clears PII, deletes notes/documents/private scans, scrubs blacklist reasons from earlier activity logs, refuses if guest is checked in, logs counts only.
6. **Reservations (12):**
   - Extends `stays` with `short_code`, `booking_source_id` (`booking_sources` seeded in `SeedPropertyDefaults`), `external_reference` (required for OTA sources), `stay_guests`, `stay_remarks` (4 kinds: `housekeeping`, `dietary`, `package`, `payment`), typed status transitions (`confirmed`, `checked_in`, `checked_out`, `cancelled`, `no_show`), and booking summary.
   - Stay creation prices each night through `QuoteStay`, enforces restrictions unless actor holds `rates.override-restrictions` and gives a reason, and numbers via `nextPropertySequence`.
   - `ChangeNightPrice` (`reservations.change-price`): updates scheduled nights in place; for charged nights, reverses live lines and reposts under `night:{id}:fix:{n}` on the current business date, writing `LogActivity` with actor and reason.
7. **Folio: charges, invoice, void & reopen (13):**
   - Manual charge posting (`folio.post-charge`) with tax calculation and `manual:{uuid}` idempotency key.
   - `CloseFolio` issues sequential `invoice_number` (`INV-{CODE}-{00001}`) via `nextPropertySequence` inside the transaction (preserved on reopen/reclose).
   - `VoidFolio` (`folio.void`) requires open folio with 0.00 balance and a reason, logs `folio.voided`.
   - `BuildFolioInvoice` (`folio.print-voucher`) returns invoice data for Closed folios only (`404` for Open/Voided).
8. **Payments, refunds, and Curlec (14):**
   - Supports configured payment methods with surcharge calculation (fixed/percent + surcharge tax posted as charge lines; payment line covers `amount + fee + tax` so balance falls by entered amount).
   - `RefundPayment` (`payment.refund`) and `VoidPayment` (same-day full refund, `voided = true`), sequential `refund_number` (`RFN-{CODE}-{00001}`) via `nextPropertySequence`, activity logged. Refund to another method requires `payment.refund-other-method`, reason, and never refunds non-cash to cash.
   - Curlec orders call `services.CurlecGateway.CreateOrder` using the server-calculated amount (never browser input). `POST /api/webhooks/curlec/test` verifies `X-Razorpay-Signature` HMAC-SHA256 against raw body, stores raw `jsonb` payload in `gateway_events` (`event_id` unique), and dispatches `jobs.ProcessCurlecEvent` to verify paid amount and post `curlec:{order_id}` idempotently. Online refunds call `services.CurlecGateway.Refund`, create `gateway_refunds` (`pending`, blocking `CloseFolio` and counting against refundable remaining), and post the folio refund line on `refund.processed` (or mark `failed` on `refund.failed`).
9. **Business dates & automatic nightly posting (20):**
   - `business_dates` (`open` → `auditing` → `closed`, at most one active per property). Both `closed` and `auditing` dates refuse user charges, payments, refunds, reversals, and folio voids.
   - `BuildAuditReadiness` detects blockers (`in_house_unit_unavailable`, `in_house_folio_closed`) and warnings (missed arrivals, overdue departures, open post-checkout folios, held credit). Normal runs refuse when any blocker is open; forced runs (`night-audit.force` + reason) skip blockers only and never skip the `ErrBusinessDateNotOver` check.
   - `RunNightAudit` runs resumable, idempotent steps: `claim_business_date`, `resolve_missed_arrivals` (no-show per `missed_arrival_policy`), `resolve_overdue_departures` (`block` or `extend_one_night`), `post_nightly_charges`, `mark_units_dirty`, `snapshot_statistics` (`daily_statistics` + `daily_revenue`), and `close_and_open_next`. Failed audits stay `auditing` with `status = 'failed'` and resume from the unfinished step.

## Rules

- Every new route uses `RequirePermission` and property scoping (`403` without permission, `404` across properties).
- Every document number (reservation, folio, invoice, receipt, refund) uses `nextPropertySequence` inside its transaction.
- Every void, refund, reopen, and night-price change writes `LogActivity` with the actor.
- Money uses `numeric.Decimal` rounded half away from zero (`Round(2)`).
- Identity numbers are encrypted with `go.laravel.com/crypt`; scans live on private storage and stream with `Cache-Control: no-store`.
- Curlec runs in test mode only, verifies HMAC-SHA256 webhook signatures, computes amounts server-side, and deduplicates by `gateway_events.event_id`.

## Data

New/altered tables in migrations `000012`–`000021`:
- `000012`: grant Phase 2 default permissions to existing default roles
- `000013`: alter `unit_types` & `units`, create `unit_groups` & `unit_blocks`
- `000014`: alter `rate_plans`, create `rate_plan_unit_types`, `daily_rates`, `rate_occupancy_prices`, `rate_plan_stay_discounts`
- `000015`: alter `guests`, create `guest_notes` & `guest_identity_documents`
- `000016`: create `booking_sources`, `stay_guests`, `stay_remarks`, alter `stays` & `stay_nights`
- `000017`: alter `folios` (`invoice_number`, `voided_at`, `voided_by`, `void_reason`), create `document_sequences`
- `000018`: alter `payments` (methods, refunds, voids, surcharges), create `gateway_payments` & `gateway_events`
- `000019`: create `business_dates`, `night_audits`, `night_audit_steps`, `night_audit_exceptions`
- `000020`: create `gateway_refunds`
- `000021`: add night audit policies on `property_settings`, `late_arrival_expected` on `stays`, create `daily_statistics` & `daily_revenue`

## Tests

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `tests/feature/role_landing_and_permissions_test.go` | Phase 1 security & role tests | Cleaner lands on `/units` (200), non-owner cannot grant Phase 2 perms they lack |
| `tests/feature/units_and_blocks_test.go` | `RoomTypeTest`, `RoomGroupTest`, `RoomTest`, `RoomBlockTest` | Unit types/groups/units CRUD, archive/restore, type-change stay guard, block overlap/stay guard/end/cancel, 403/404 |
| `tests/feature/rates_and_discounts_test.go` | `RatePlanTest`, `RateTest`, `RateCalendarTest`, `RateQuoteServiceTest`, `StayDiscountTest` | Per-unit/per-guest/occupancy pricing, LOS discounts (20% from night 2 = 520.00), restrictions, bulk save, 12m extend, calendar, 403/404 |
| `tests/feature/availability_test.go` | `AvailabilityServiceTest`, `FreeUnitsTest` | Live counts excluding archived/maintenance/booked/blocked units, 403/404 |
| `tests/feature/guests_and_privacy_test.go` | Estatell `Guests/` tests | Guest CRUD/VIP/blacklist/notes, encrypted ID docs + private scan streaming + reveal logging, PDPA anonymization, 403/404 |
| `tests/feature/reservations_phase2_test.go` | `CreateReservationTest`, `BookingSourceTest`, `SaveReservationRemarksTest`, `ChangeNightPriceTest`, `AttachGuestTest`, `BookingSummaryTest` | Booking sources, short code, restriction override, guest change, remarks (no dietary text logged), night price change (300→220 + `:fix:1` & `:fix:2`), summary, 403/404 |
| `tests/feature/folio_invoices_and_voids_test.go` | Estatell `Folio/` tests | Manual charges with tax, close issues sequential invoice number, invoice 404 when open/voided, void folio requires 0 balance + reason + activity log, 403/404 |
| `tests/feature/folio_ui_permissions_test.go` | Estatell `Folio/` UI permission checks | Server-decided `can*` flags and row actions on `Stays/Folio`, `onlinePaymentsEnabled` toggle |
| `tests/feature/payments_refunds_and_curlec_test.go` | Estatell `Payments/` + `CurlecSetup` | Surcharge + tax math (105.40 / 102.16), refunds, cash-only refund rule, same-day void, Curlec HTTP gateway via `httpclienttest`, queued webhook job (`queuetest`), online refunds + `refund.processed` webhook, missing-keys disablement, 403/404 |
| `tests/feature/night_audit_test.go`, `night_audit_recovery_test.go`, `night_audit_readiness_and_stats_test.go` | Estatell `NightAudit/` tests | Business dates open→auditing→closed, readiness blockers vs force, date-not-ended gate, auditing posting refusals, missed arrivals, overdue departures, `daily_statistics` + `daily_revenue` KPIs, resume after failure, 403/404 |

## Open questions

None.
