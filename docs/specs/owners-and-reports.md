# Phase 3c: Unit owners, owner portal, owner statements, property costs, and legal reports

**Scope:** Core (from [features.md](../features.md) sections 36, 37, 22)
**Status:** Done

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

### Unit owners and owner portal (36)
- Docs:
  - `docs/36-unit-owners/01-overview.md`
  - `docs/36-unit-owners/02-data-model.md`
  - `docs/36-unit-owners/03-staff-pages.md`
  - `docs/36-unit-owners/04-owner-portal.md`
  - `docs/36-unit-owners/05-build-plan.md`
  - `docs/37-owner-statements/07-owner-payments.md` (bank accounts section)
- Code (behaviour reference only): `app/Actions/UnitOwners/`, `app/Services/UnitOwners/`, `app/Actions/OwnerStatements/SaveOwnerBankAccount.php`
- Tests:
  - `tests/Feature/UnitOwners/StaffUnitOwnersTest.php`
  - `tests/Feature/UnitOwners/StaffRoomOwnershipTest.php`
  - `tests/Feature/UnitOwners/StaffUnitOwnerLoginTest.php`
  - `tests/Feature/UnitOwners/EnsureUnitOwnerAccessTest.php`
  - `tests/Feature/UnitOwners/OwnerIsolationTest.php`
  - `tests/Feature/UnitOwners/OwnerLinksTest.php`
  - `tests/Feature/UnitOwners/OwnerDashboardTest.php`
  - `tests/Feature/UnitOwners/OwnerCalendarTest.php`
  - `tests/Feature/UnitOwners/OwnerBookingsTest.php`
  - `tests/Feature/UnitOwners/OwnerAmountsTest.php`
  - `tests/Feature/UnitOwners/IdentitySafetyTest.php`

### Property costs, owner statements, payouts, and forecast (37)
- Docs:
  - `docs/37-owner-statements/01-overview.md`
  - `docs/37-owner-statements/02-calculation.md`
  - `docs/37-owner-statements/03-data-model.md`
  - `docs/37-owner-statements/04-staff-pages.md`
  - `docs/37-owner-statements/05-owner-portal.md`
  - `docs/37-owner-statements/06-build-plan.md`
  - `docs/37-owner-statements/07-owner-payments.md`
- Code (behaviour reference only): `app/Actions/OwnerStatements/`, `app/Services/OwnerStatements/`
- Tests:
  - `tests/Feature/OwnerStatements/CalculatorTest.php`
  - `tests/Feature/OwnerStatements/PropertyCostTest.php`
  - `tests/Feature/OwnerStatements/IssueOwnerStatementTest.php`
  - `tests/Feature/OwnerStatements/StaffOwnerStatementTest.php`
  - `tests/Feature/OwnerStatements/OwnerStatementPortalTest.php`
  - `tests/Feature/OwnerStatements/OwnerPayoutsTest.php`
  - `tests/Feature/OwnerStatements/SettingsTest.php`

### Legal reports (22)
- Docs:
  - `docs/22-reports/01-core-reports.md`
- Code (behaviour reference only): `app/Services/Reports/PoliceReport.php`, `app/Services/Reports/NonNationalGuestsReport.php`, `app/Services/Reports/TourismTaxByUnit.php`, `app/Services/Reports/StayUnits.php`, `app/Services/Reports/GuestIdentities.php`, `app/Actions/Reports/LogIdentityExport.php`
- Tests:
  - `tests/Feature/Reports/GuestRegisterReportsTest.php`
  - `tests/Feature/Reports/ReportExportTest.php`

## What changes for short-term rentals

- **Co-ownership shares totaling 100% + management fee:** Estatell limits each room to a single owner and stores `owner_share_percent` (operator/owner split). Roommah supports both single owners (`100.00%`) and co-owners per unit via `unit_ownership_periods` (date window + `management_fee_percent`, default `30.00%` matching Estatell's 70/30 split) and `unit_ownership_shares` (must total exactly `100.00%` for any period with owners).
- **Ledger-only statement math:** Owner statements calculate unit revenue strictly from the immutable ledger (`folio_lines` with `kind = 'charge'` and `source_type = 'stay_night'`, excluding voided folios, including reversals and price corrections), never from unposted scheduled `stay_nights`. Folio discount lines (`kind = 'adjustment'`) are not owner revenue (decision 76). The 12-month forecast combines already-posted nights with confirmed/checked-in/checked-out scheduled future nights.
- **Deterministic leftover-sen allocation:** Whenever a cost pool, partial-month handover, or co-owner split does not divide evenly into whole sen, leftover sen are assigned deterministically using the largest-remainder method (tie-broken by weight descending, then entity ID ascending), so parts always add up to the exact total.
- **Immutable owner payout ledger:** Instead of a mutable payment-status row, payouts are immutable `owner_payouts` entries recorded against an `issued` statement with a `nextPropertySequence` document number (`OP-{CODE}-00001`), a unique `idempotency_key`, a hard cap at the remaining amount owed across the month's revisions, a masked bank snapshot, and `LogActivity`.
- **Bank account reveal audit:** Bank account numbers are encrypted at rest with `go.laravel.com/crypt`. Staff pages show masked numbers (`••••1234`) by default; only staff with `owner-statements.manage` can call the audited reveal endpoint (`unit_owner.bank_account_revealed`).
- **Always-on core STR modules (no off-by-default flag):** Unit owners, statements, costs, and legal reports are core STR workflows gated by permissions rather than an off-by-default feature flag.
- **Downloads:** Issued statements and payout vouchers use the PDF renderer approved in decision 68. Legal reports offer PDF and stream UTF-8 CSV via `web.StreamDownload`. See [reports-requests-group.md](reports-requests-group.md).

## Behaviour

### 1. Unit owners, ownership shares, bank accounts, and owner portal
1. Staff with `unit-owners.view` view `/p/{code}/settings/unit-owners` (active owners, ownership periods/shares, portal login status, masked bank account summary) and `/p/{code}/settings/unit-owners/configuration`.
2. Staff with `unit-owners.manage` create, edit, and archive unit owners (individual or company with PIC details; archiving is refused while the owner holds an open or current/future ownership share; archiving revokes any open portal link).
3. Staff with `unit-owners.manage` set/change an owner's portal login email:
   - New email creates a separate `users` row with `is_unit_owner = true`, `property_id = nil`, verified email, `must_change_password = true`, an `active` `unit_owner_users` link, and a one-time welcome notification/message.
   - Existing `is_unit_owner` user receives a `pending` `unit_owner_users` link and an invitation email; they accept or decline at `/owner`.
   - Staff/admin accounts, open staff invitations, deactivated users, or emails used by another owner at the property are refused without writing anything.
   - Staff can resend a `pending` invitation (5-minute cooldown) or reset a temporary password (only if this property is the login's sole open link).
4. Staff with `unit-owners.manage` manage unit ownership periods and co-ownership shares:
   - Assign a new period (`starts_on`, optional `ends_on`, `management_fee_percent`, and `shares[]` totaling exactly `100.00%`). Overlapping periods on the same unit are refused under a `units FOR UPDATE` lock and a Postgres `EXCLUDE USING gist` constraint.
   - Update `management_fee_percent` / `shares[]` (still totaling `100.00%`) only before any statement exists for an overlapping month.
   - End an open period (`ends_on >= starts_on`) for handovers or returning a unit to operator-only.
5. Staff with `unit-owners.manage` configure portal visibility (`unit_owner_show_amounts`), `owner_revenue_base` (`before_ota` / `after_ota`), `owner_default_management_fee_percent`, and `booking_sources.ota_commission_percent` (OTA sources only).
6. Bank accounts: staff with `unit-owners.manage` or `owner-statements.manage`, or the owner at `/owner/{code}/bank`, save bank name, account name, account number (encrypted at rest), and optional SWIFT code. Real changes write `unit_owner.bank_account_changed` with masked numbers only. Staff without `owner-statements.manage` always see `••••1234` and get `403` on the reveal endpoint; staff with `owner-statements.manage` can reveal via `POST /p/{code}/settings/unit-owners/{owner}/bank/reveal`, logging `unit_owner.bank_account_revealed` without the number.
7. Owner portal (`/owner` and `/owner/{code}/...`):
   - Separate outside users (`is_unit_owner = true`), never a staff membership, `404` on every `/p/{code}` route. Staff/admin get `404` on `/owner`.
   - Uses the exact same `/login`, TOTP 2FA (`/two-factor-challenge`, `/account/security`), and new-device email OTP (`/login/verify-device`) flows as staff.
   - Every portal query runs through `OwnerPortalScope` built from the active `unit_owner_users` link. Another owner's unit, stay, statement, or payout ID returns `404`.
   - Stays show unit, dates, guest counts, status, source, and (when `unit_owner_show_amounts` is on) owner-share revenue — never guest name, email, phone, identity documents, notes, or reservation code.

### 2. Property costs and 12-month forecast
1. Staff with `owner-statements.view` view `/p/{code}/finance/property-costs` filtered by month or all.
2. Staff with `owner-statements.manage` create, edit, stop (`ends_on` at end of chosen month for `monthly` costs), and archive costs.
3. Each cost has `name`, `category`, `amount > 0`, `recurrence` (`once` or `monthly`), `starts_on`, optional `ends_on` (`monthly` only), `scope` (`all_units` or `chosen_units` with ≥ 1 active unit of the property), and `allocation` (`equally` or `by_nights`).
4. Editing or archiving a past cost never changes issued statements; those statements become flagged **Out of date**.
5. The 12-month forecast runs `CalculateOwnerForecast` from the current business month across 12 calendar months without storing drafts: monthly costs recur through `ends_on`, one-off costs appear only in their month, ownership periods stop at `ends_on`.

### 3. Owner statements and owner payouts
1. Staff with `owner-statements.view` view `/p/{code}/finance/owner-statements?month=YYYY-MM` and `/p/{code}/finance/owner-statements/{owner}/{month}` (draft calculation or latest issued snapshot, out-of-date diff, revision history, masked bank account, payouts).
2. Staff with `owner-statements.manage` issue (completed months only: last day of month < `business_date`), reissue (creates revision `N+1` with a new `OS-{CODE}-00001` number via `nextPropertySequence`, marks revision `N` `superseded` with `superseded_at` and `superseded_by_id`), issue all (`Not issued` and `Out of date` owners for a completed month), and archive statements (refused on an `issued` statement that already has payouts; superseded statements and unpaid issued statements may be archived).
3. Staff with `owner-statements.manage` record immutable payouts against an `issued` statement (`POST /p/{code}/finance/owner-statements/{statement}/payouts`) with `amount > 0`, `paid_on <= business_date`, `method`, optional `reference`/`notes`, and required/auto `idempotency_key`. Capped at `statement.owner_amount - sum(existing payouts for owner+month)`. Refused when `owner_amount <= 0` or `amount > remaining_owed`.

### 4. Legal reports and CSV exports
1. Staff with `reports.view` open `/p/{code}/reports/police`, `/p/{code}/reports/non-national-guests`, and `/p/{code}/reports/tourism-tax`.
2. Staff with `reports.view` stream CSV downloads via `POST .../export`.
3. Identity document numbers are decrypted ONLY when the actor also holds `reports.view-documents`; otherwise numbers are masked (`•••• 1234`).
4. Every CSV export streams via `web.StreamDownload`, writes UTF-8 BOM, prefixes any cell starting with `=`, `+`, `-`, `@`, `\t`, or `\r` with `'`, formats dates and timestamps in the property time zone (`property_settings.time_zone`), and logs `report.exported` in `activity_logs` with `report_key`, `from`, `to`, `rows`, and `decrypted_documents` — never writing document numbers to logs.

## Rules

### Money rules (exact numbers from Estatell)
- **Precision & rounding:** All money uses `numeric.Decimal`, rounded half-away-from-zero (`Round(2)` / `Div(..., 2)`), never `float64`.
- **Worked example (May 2027, 10 units, Unit A-1 100% owned, management fee 30% / owner ratio 70%):**
  - 10 posted direct nights × `200.00` = `2000.00`; 10 posted Airbnb nights (15% OTA commission) × `200.00` = `2000.00` before OTA / `1700.00` after OTA.
  - Cost 1: Cleaning supplies `300.00` once, all 10 units equally → `30.00` on A-1.
  - Cost 2: Utilities `1550.00` monthly, all units by nights (20 of 155 nights) → `200.00` on A-1. Total costs = `230.00`.
  - **Before OTA (30% fee / 70% owner):** Revenue `4000.00`, Costs `230.00`, Net `3770.00`, Owner `2639.00`, Operator/fee `1131.00`.
  - **After OTA (30% fee / 70% owner):** Revenue `3700.00`, Costs `230.00`, Net `3470.00`, Owner `2429.00`, Operator/fee `1041.00`.
  - **Before OTA (10% fee / 90% owner):** Owner `3393.00`, Operator/fee `377.00`.
- **OTA commissions:** `0.00%` → `100.00`; `15.25%` on `100.00` → `84.75`; `100.00%` → `0.00`. Non-OTA sources always have `0.00%`.
- **Negative results:** Costs `1.00`, Revenue `0.00`, Net `-1.00`:
  - Fee `37.50%` (owner ratio `62.50%`) → Owner `-0.63`, Operator `-0.37`.
  - Fee `100.00%` (owner ratio `0.00%`) → Owner `0.00`, Operator `-1.00`.
  - Fee `0.00%` (owner ratio `100.00%`) → Owner `-1.00`, Operator `0.00`.
  - Negative owner amounts keep their `-` sign everywhere; never clamped to `0.00`.
- **Mid-month handover (May 2027, 31 days, `230.00` cost on Unit A-1):**
  - Owner 1 holds 1–14 May (14 days): `103.87`. Owner 2 holds 15–31 May (17 days): `126.13`. Sum = `230.00`.
- **Co-ownership & leftover-sen rule:**
  - Shares per unit period must sum to exactly `100.00%`.
  - `100.01` split `50.00%` / `50.00%` → `50.01` (lower `unit_owner_id`) and `50.00` → sum `100.01`.
  - `70.00` split `33.34%` / `33.33%` / `33.33%` → `23.34`, `23.33`, `23.33` → sum `70.00`.
  - `0.01` cost split equally across 2 units → `0.01` (lower `unit_id`) and `0.00` → sum `0.01`.
- **Cost unit pool:** A property cost's unit pool for a statement month (`firstDay..lastDay`, evaluated in the property's time zone) includes only units that existed during that month (`created_at` on or before `lastDay`, and `archived_at` is null or on or after `firstDay`). Chosen-units costs (`property_cost_units`) filter against the same month-active unit set. Issued statements are immutable and never recalculated; the rule applies to previews, forecasts, and future issues.
- **Ledger-only rule:** Unposted `stay_nights` contribute `0.00` to statements. Reversed night charges net to `0.00`. Price-corrected nights reflect the net of original + reversal + corrected `folio_lines`.
- **Statement immutability:** Postgres trigger blocks `DELETE` and blocks `UPDATE` on all monetary, date, revision, number, and snapshot columns; only `issued -> superseded` and `issued|superseded -> archived` transitions are permitted.
- **Payout cap & idempotency:** Replaying an `idempotency_key` returns the existing payout without creating a duplicate. Paying more than `statement.owner_amount - already_paid_for_month` is rejected.

## Data

### Permissions (`models/role.go` + backfill migration)
- `unit-owners.view` (Owner, Manager, Finance)
- `unit-owners.manage` (Owner, Manager)
- `owner-statements.view` (Owner, Manager, Finance)
- `owner-statements.manage` (Owner, Manager, Finance)
- `reports.view` (Owner, Manager, Finance)
- `reports.view-documents` (Owner, Manager)

### Tables
- `users` (altered): `is_unit_owner boolean default false not null`, CHECK `not (is_unit_owner and (property_id is not null or is_admin))`
- `property_settings` (altered): `unit_owner_show_amounts boolean default false`, `owner_revenue_base varchar(20) default 'before_ota'`, `owner_default_management_fee_percent numeric(5,2) default 30.00`
- `booking_sources` (altered): `ota_commission_percent numeric(5,2) default 0.00` (CHECK `type = 'ota' or ota_commission_percent = 0`)
- `folio_lines` (altered): `tax_id bigint null references taxes(id) on delete restrict`
- `unit_owners`: property-scoped individual/company owner profiles, `archived_at`
- `unit_owner_users`: property-scoped link between `unit_owners` and `users` (`pending`, `active`, `revoked`)
- `unit_ownership_periods`: property-scoped unit date window `[starts_on, ends_on]` + `management_fee_percent`, GiST exclusion constraint preventing overlapping periods on the same unit
- `unit_ownership_shares`: property-scoped co-owner share percentages per period (`share_percent > 0`), enforced to sum to `100.00`
- `unit_owner_bank_accounts`: property-scoped encrypted bank details (`account_number_encrypted`, `account_number_last4`, optional `swift_code`)
- `property_costs` & `property_cost_units`: property-scoped one-off and monthly costs (`all_units` / `chosen_units`, `equally` / `by_nights`, `archived_at`)
- `owner_statements`: immutable property-scoped issued statements (`number` via `nextPropertySequence`, `revision`, `status`, decimal figures, owner-safe jsonb `snapshot`, immutability trigger)
- `owner_payouts`: immutable property-scoped payouts against an issued statement (`number` via `nextPropertySequence`, `amount`, `paid_on`, `method`, `bank_snapshot` jsonb masked, unique `idempotency_key`, immutability trigger)

## Pages and routes

### Staff routes (`/p/{code}/...`, all behind `EnsurePropertyAccess` + `RequirePermission`)
- Unit owners:
  - `GET /settings/unit-owners` (`unit-owners.view`) — `Settings/UnitOwners.tsx`
  - `GET /settings/unit-owners/configuration` (`unit-owners.view`) — `Settings/UnitOwnerConfiguration.tsx`
  - `POST /settings/unit-owners` (`unit-owners.manage`)
  - `PUT /settings/unit-owners/{owner}` (`unit-owners.manage`)
  - `DELETE /settings/unit-owners/{owner}` (`unit-owners.manage`, archive)
  - `PUT /settings/unit-owners/configuration` (`unit-owners.manage`)
  - `PUT /settings/unit-owners/configuration/ota-commissions/{source}` (`unit-owners.manage`)
  - `POST /settings/unit-owners/{owner}/login/resend` (`unit-owners.manage`)
  - `POST /settings/unit-owners/{owner}/login/reset` (`unit-owners.manage`)
  - `POST /settings/unit-ownerships` (`unit-owners.manage`)
  - `PUT /settings/unit-ownerships/{period}` (`unit-owners.manage`)
  - `POST /settings/unit-ownerships/{period}/end` (`unit-owners.manage`)
  - `PUT /settings/unit-owners/{owner}/bank` (`unit-owners.manage`)
  - `POST /settings/unit-owners/{owner}/bank/reveal` (`owner-statements.manage`)
- Property costs:
  - `GET /finance/property-costs` (`owner-statements.view`) — `Finance/PropertyCosts.tsx`
  - `POST /finance/property-costs` (`owner-statements.manage`)
  - `PUT /finance/property-costs/{cost}` (`owner-statements.manage`)
  - `POST /finance/property-costs/{cost}/stop` (`owner-statements.manage`)
  - `DELETE /finance/property-costs/{cost}` (`owner-statements.manage`, archive)
- Owner statements & payouts:
  - `GET /finance/owner-statements` (`owner-statements.view`) — `Finance/OwnerStatements.tsx`
  - `POST /finance/owner-statements/issue-all` (`owner-statements.manage`)
  - `GET /finance/owner-statements/{owner}/{month}` (`owner-statements.view`) — `Finance/OwnerStatementShow.tsx`
  - `POST /finance/owner-statements/{owner}/{month}` (`owner-statements.manage`, issue/reissue)
  - `POST /finance/statements/{statement}/archive` (`owner-statements.manage`)
  - `POST /finance/statements/{statement}/payouts` (`owner-statements.manage`)
- Legal reports:
  - `GET /reports/police` (`reports.view`) — `Reports/Police.tsx`
  - `POST /reports/police/export` (`reports.view`)
  - `GET /reports/non-national-guests` (`reports.view`) — `Reports/NonNationalGuests.tsx`
  - `POST /reports/non-national-guests/export` (`reports.view`)
  - `GET /reports/tourism-tax` (`reports.view`) — `Reports/TourismTax.tsx`
  - `POST /reports/tourism-tax/export` (`reports.view`)

### Owner portal routes (behind `auth.Authenticate` + `EnsureUnitOwnerPortal` / `EnsureUnitOwnerProperty`)
- `GET /owner` — `Owner/Index.tsx` (scoped to `currentUser.ID` links; auto-redirects when 1 active link & 0 pending)
- `POST /owner/links/{link}/accept` (scoped to `link.UserID == currentUser.ID && Pending`, else `404`; throttled 20/min)
- `POST /owner/links/{link}/decline` (scoped to `link.UserID == currentUser.ID && Pending`, else `404`; throttled 20/min)
- `GET /owner/{code}` — `Owner/Dashboard.tsx` (scoped via `OwnerPortalScope`)
- `GET /owner/{code}/units/{unit}` — `Owner/UnitShow.tsx` (404 if unit not in `OwnerPortalScope`)
- `GET /owner/{code}/calendar` — `Owner/Calendar.tsx` (scoped via `OwnerPortalScope`)
- `GET /owner/{code}/stays` — `Owner/Stays.tsx` (scoped via `OwnerPortalScope`; `?unit=` checked against owned units else `404`)
- `GET /owner/{code}/stays/{stay}` — `Owner/StayShow.tsx` (404 if stay has no owned nights for this owner; zero guest PII)
- `GET /owner/{code}/statements` — `Owner/Statements.tsx` (latest issued statements for `OwnerPortalScope` + 12-month forecast when `unit_owner_show_amounts` is on)
- `GET /owner/{code}/statements/{statement}` — `Owner/StatementShow.tsx` (404 if statement belongs to another owner/property or not issued)
- `GET /owner/{code}/payouts` — `Owner/Payouts.tsx` (payouts for `OwnerPortalScope`)
- `GET /owner/{code}/payouts/{payout}` — `Owner/PayoutShow.tsx` (404 if payout belongs to another owner/property)
- `GET /owner/{code}/bank` — `Owner/Bank.tsx` (owner's own bank account + change history)
- `PUT /owner/{code}/bank` (updates owner's own encrypted bank account; logs `by: "owner"`)

## Tests

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `tests/feature/unit_owners_test.go` | `StaffUnitOwnersTest`, `StaffRoomOwnershipTest`, `StaffUnitOwnerLoginTest`, `OwnerPayoutsTest` | Owner CRUD/archive, 100% share validation, co-ownership & handovers, overlap refusal, portal login lifecycle, encrypted bank account + masked/reveal audit, 403/404 permissions |
| `tests/feature/owner_portal_test.go` | `EnsureUnitOwnerAccessTest`, `OwnerIsolationTest`, `OwnerLinksTest`, `OwnerDashboardTest`, `OwnerCalendarTest`, `OwnerBookingsTest`, `IdentitySafetyTest` | Two owners same property + two properties 404 isolation on unit/stay/statement/payout IDs, zero guest PII leakage, 2FA/device OTP login, staff blocked from `/owner` and owner blocked from `/p/{code}`, link accept/decline |
| `tests/feature/property_costs_and_forecast_test.go` | `PropertyCostTest`, `CalculatorTest` | Cost CRUD/stop/archive, all/chosen units, equal/by-nights + fallback, leftover-sen deterministic split, 12-month forecast with recurring + one-off + ending ownership, 403/404 permissions |
| `tests/feature/owner_statement_math_test.go`, `tests/feature/owner_statements_and_payouts_test.go` | `CalculatorTest`, `IssueOwnerStatementTest`, `StaffOwnerStatementTest`, `OwnerStatementPortalTest`, `OwnerPayoutsTest`, `SettingsTest` | Estatell worked example (Before/After OTA, 70/30, 90/10), negative results (`-0.63/-0.37`), handover (`103.87/126.13`), ledger-only (unposted nights ignored, reversals net out), co-owner leftover-sen splits, immutable issue/reissue/superseded/archive + `nextPropertySequence`, immutable payouts capped at owed + idempotency + `LogActivity`, 403/404 permissions |
| `tests/feature/legal_reports_test.go` | `GuestRegisterReportsTest`, `ReportExportTest` | Police register (all + foreign filter, booker fallback, property TZ timestamps), Non-national guests (primary guest/booker nationality, missing-nationality note, nights in range, totals), Tourism tax (foreign-only taxes, reversals, by-unit totals), document masking vs `reports.view-documents` decryption, streaming CSV + formula injection prefix (`= + - @`), export audit log with zero doc numbers, 403/404 permissions |

## Open questions

None (autonomous decisions recorded in [decisions.md](../decisions.md)).
