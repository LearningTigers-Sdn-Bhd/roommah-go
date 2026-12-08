# Credit control, AR aging and statements (6e)

**Scope:** Port (from [features.md](../features.md))
**Status:** Implemented

## Open questions

None.

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs: `docs/15-city-ledger/04-credit-control-and-reports.md`
- Code (read for behaviour only):
  - `app/Actions/CityLedger/RecordCreditOverride.php`
  - `app/Services/CityLedger/CreditExposure.php`
  - `app/Services/CityLedger/CreditCheck.php`
  - `app/Services/CityLedger/AgingReport.php`
  - `app/Services/CityLedger/StatementBuilder.php`
  - `app/Services/Reservations/StayChargeTotal.php` / `StayTotal.php`
- Tests (the expected results):
  - `tests/Feature/CityLedger/CreditControlTest.php`
  - `tests/Feature/CityLedger/ArReportsTest.php`
  - `tests/Feature/CityLedger/CityLedgerReportPagesTest.php`

## What changes for short-term rentals

- **Clashes with `AGENTS.md` and how Roommah resolves them:**
  1. **No stored exposure, balances, or overdue flags:** All exposure figures (`openAr`, `openFolios`, `exposure`, `headroom`), aging buckets, and statement running balances are calculated directly from `ar_invoices`, `ar_payments`, `ar_allocations`, `folios`, and `folio_lines` using `numeric.Decimal`, in a constant number of SQL queries. Batch exposure and aging each read their figures in one SQL statement.
  2. **PDF and CSV exports (Decisions 42, 64, 68):** Statement PDF and Aging PDF render on demand with the report download handler and `integrations/pdfdoc` (`gopdf`). Aging CSV streams via the same handler with `SanitizeCSVCell` formula-injection neutralization (covering leading spaces/tabs and `=`, `+`, `-`, `@`).
  3. **Stay charge total:** Roommah computes `StayChargeTotal` across live units (`confirmed` / `checked_in`) in a `stay_group` from unposted `stay_nights`, scheduled `stay_add_ons`, applicable discounts, and linked taxes (`actions/access/tax_calculator.go`).
  4. **Terminology:** UI labels open company folio balances `"Open folios"` (never `"In-house"`, since unbilled departed/cancelled folios count too).

## Dependencies and Roommah files touched

- **Depends on:** 6a (`city-ledger-companies.md` for `credit_limit`), 6c (`ar-invoices.md`), 6d (`ar-payments.md`).
- **Touches:**
  - `database/migrations/` (grant `company.credit-override` to Owner and Manager) and `database/migrations/migrations.go`
  - `models/role.go` (`PermCompanyCreditOverride`)
  - `actions/ledger/credit_exposure.go`, `credit_check.go`, and `credit_stay_charges.go` (booking, company change, check-in, and folio warning)
  - `actions/ledger/stay_company.go`, `actions/ledger/stays.go` (enforce `CreditCheck` with optional `overrideReason`)
  - `actions/reports/ar_aging.go`, `actions/reports/company_statement.go` (layer 3)
  - `handlers/reports/reportdownloads/` and the shared `integrations/pdfdoc` table renderer
  - `handlers/cityledger/araging/`, `handlers/cityledger/companystatements/`
  - `handlers/cityledger/citycompanies/` (attach `exposure` and the `overLimit` badge)
  - `routes/city_ledger.go`, `routes/staff_navigation.go`
  - `resources/js/pages/Finance/CityLedger/Aging.tsx`, `Companies/Statement.tsx`

## Decisions made

- Read the three exposure inputs in a single PostgreSQL statement. One snapshot keeps a concurrent settlement from appearing in both ledgers. The same exposure drives company badges and the settlement warning.
- The aging date sets days past due using current open invoices and current allocations, as in Estatell’s page tests. The report caps future dates at the business date. Statements also cap their end date and bring a later start date back to the end date.
- Reuse Roommah’s unposted charge projection and snapshotted nightly amounts, which already include applied rate-plan discounts. Use linked taxes on both nights and add-ons. Booking-time discount references follow [folio discounts](folio-discounts.md).
- Use `credit_override_reason` on booking, company change, and check-in forms. Booking price overrides already use `override_reason`. Record the override in the same transaction as the staff action.
- Use the report catalogue and existing sanitized CSV, letterhead, and PDF renderers. Give the aging and statement pages their own `company.view` routes. Order statement entries by date and document number as specified.
- The Open AR floor can reduce exposure on settlement when a company has net AR credit. Settlement remains available and the warning uses exposure before settlement.

## Behaviour

1. **Credit exposure (`CreditExposure`):**
   - `Open AR`: `max(0, sum(non-void ar_invoices.amount) - sum(non-void ar_payments.amount))`. Note that allocations do not change Open AR (they move payment money from unallocated credit to invoices within the same company). A net credit balance clamps to `0.00` because credit does not increase the credit limit.
   - `Open folios`: sum of `max(0, folio_balance)` across every Open folio of the property where `payer_company_id = company.id` (Master or ThirdParty), regardless of stay status (departed or cancelled stays with unbilled Open folios still count until settled to AR; once settled the folio closes so debt is never double-counted). Closed, voided, and negative-balance folios are ignored.
   - `Exposure = Open AR + Open folios`.
   - `Headroom = credit_limit - Exposure` (nullable when `credit_limit` is null; can be negative when over limit).
   - Over-limit companies show an **Over limit** danger badge on the Companies list and company header; there is no automatic payment hold.
2. **Credit check & override (`CreditCheck`, `company.credit-override`):**
   - Refuses with `credit_limit_exceeded` when `credit_limit != nil` and `exposure + additional > credit_limit`, returning `{exposure, limit, overBy}`. No limit always passes.
   - Where checked:
     - **Create booking / group booking** and **Change booking company (`UpdateStayCompany` / `UpdateStayGroupCompany`)**: `additional = StayChargeTotal` (unposted nights, add-ons, discounts, and tax — e.g. RM `880.00` + `18%` tax checks RM `1,038.40`). Clearing the company (`company_id = nil`) is never credit-checked.
     - **Check-in**: `additional = 0.00`.
     - **Settle to City ledger**: **never refused** (settling moves Open folio balance into Open AR with zero net exposure change). Displays a non-blocking warning when over limit (`"{Company} is over its credit limit by {CUR} {overBy}. The invoice is still issued."`).
   - Staff with `company.credit-override` (Owner, Manager) may supply a non-blank `credit_override_reason` to bypass `credit_limit_exceeded`. Passing logs `credit.overridden` on the company with `{action, exposure, limit, amount, reason}`. Blank reason still refuses.
3. **AR aging report (`GET /p/{code}/finance/city-ledger/aging`, `company.view`):**
   - `As at` date defaults to the property's business date.
   - Buckets Open AR invoices with balance `> 0.00` by `daysPastDue = asAt - due_on`:
     - `Current`: `<= 0` (`due_on >= asAt`)
     - `1-30`: `1..30`
     - `31-60`: `31..60`
     - `61-90`: `61..90`
     - `Over 90`: `> 90`
   - `Credit`: `-unallocatedPayments` (negative amount).
   - `Total`: sum of all 5 buckets plus `Credit` (company's AR balance; may be negative).
   - Excludes companies with zero owed and zero credit. Sorted alphabetically by company name, plus a Totals row. Supports CSV (`.../aging.csv`) and PDF (`.../aging.pdf`) downloads.
4. **Statement of account (`GET .../companies/{company}/statement`, `company.view`):**
   - Date range `from`..`to` defaults to first of current month through property business date.
   - `Opening balance`: company AR balance at end of `from - 1 day` (`sum(non-void ar_invoices where issued_on < from) - sum(non-void ar_payments where received_on < from)`).
   - `Lines`: non-void invoices (`+`), credit notes (`-`), and payments (`-`, shown once at full amount, not split by allocation) with dates in `[from, to]`, ordered by date then document number, each carrying a running balance.
   - `Closing balance = openingBalance + sum(lines)`.
   - Also shows **Payments on bookings** (folio payments on company-paid folios in `[from, to]`, displayed outside the AR balance) and aging buckets as at `to` (labelled `"as at today's allocations"`).
   - PDF download at `.../statement.pdf` via `gopdf`.

## Rules

Exact reference numbers from `CreditControlTest.php` and `ArReportsTest.php`:

- **Open AR:** Invoices `400.00` + `100.00` (ignoring `999.00` void) minus payment `150.00` (ignoring `777.00` voided) = `350.00`. Adding RM `5,000.00` payment clamps Open AR to `0.00`. Allocating `150.00` to `400.00` invoice leaves Open AR unchanged at `250.00`.
- **Open folios:** Open Master `300.00`, Open Master `-50.00` (ignored), Closed `900.00` (ignored), Voided `900.00` (ignored), Cancelled stay Open Master `900.00`, Completed stay Open Master `900.00`, Open ThirdParty `100.00` -> total `2,200.00`.
- **Settle neutrality:** Limit `1,000.00`, Open AR `800.00`, Open folio `200.00` -> exposure `1,000.00`. After settling `200.00` -> Open AR `1,000.00`, Open folios `0.00`, exposure still `1,000.00`.
- **Headroom & check:** Limit `1,000.00`, Open AR `400.00`, Open folio `250.00` -> exposure `650.00`, headroom `350.00`. With Open AR `900.00` and limit `1,000.00`:
  - `additional = 0.00` -> allowed, `overBy = 0.00`
  - `additional = 100.00` -> allowed, `overBy = 0.00`
  - `additional = 100.01` -> refused, `overBy = 0.01`
  - `additional = 350.00` -> refused, `overBy = 250.00`
- **Aging buckets (`asAt = 2026-10-31`, invoice `100.00`):**
  - `2026-11-30` or `2026-10-31` -> `Current`
  - `2026-10-30` or `2026-10-01` -> `1-30`
  - `2026-09-30` or `2026-09-01` -> `31-60`
  - `2026-08-31` or `2026-08-02` -> `61-90`
  - `2026-08-01` -> `Over 90`
- **Aging partial balance & credit:** Invoice `500.00` due `2026-10-20` minus credit note `100.00` minus allocation `150.00` -> `1-30 = 250.00`. Invoice `300.00` current + unallocated payment `120.00` -> `Current = 300.00`, `Credit = -120.00`, `Total = 180.00`. Company `Alpha` (`10.00` owed) + `Bravo` (`75.00` credit) + `Empty` (`0.00`) -> rows `[Alpha, Bravo]`, totals `-65.00`.
- **Statement (`2026-10-01` to `2026-10-31`):**
  - Prior: invoice `1,000.00` (`2026-08-31`), payment `200.00` (`2026-09-15`) -> opening `800.00`.
  - In range: `F-1` `+500.00` (`2026-10-02`, balance `1,300.00`), `CN-1` `-100.00` (`2026-10-10`, balance `1,200.00`), `R-1` `-300.00` (`2026-10-10`, balance `900.00`). Voided `777.00` payment, void `888.00` invoice, and `2026-11-05` `50.00` invoice excluded -> closing `900.00`.
- **Permissions:**

| Permission | Allows | Default roles |
| --- | --- | --- |
| `company.credit-override` | Override credit limit refusal with a required reason | Owner, Manager |
| `company.view` | View aging report, statement tab, CSV and PDF exports | Owner, Manager, Operations, Finance |

## Data

No new tables. Reads `companies`, `ar_invoices`, `ar_payments`, `ar_allocations`, `folios`, `folio_lines`, `stay_groups`, `stays`, `stay_nights`, and `stay_add_ons`. Logs `credit.overridden` in `activity_logs`.

## Pages and routes

| Page / Action | Route | Permission |
| --- | --- | --- |
| AR Aging report | `GET /p/{code}/finance/city-ledger/aging` | `company.view` |
| AR Aging CSV | `GET /p/{code}/finance/city-ledger/aging.csv` | `company.view` |
| AR Aging PDF | `GET /p/{code}/finance/city-ledger/aging.pdf` | `company.view` |
| Company Statement tab | `GET /p/{code}/finance/city-ledger/companies/{company}/statement` | `company.view` |
| Company Statement PDF | `GET /p/{code}/finance/city-ledger/companies/{company}/statement.pdf` | `company.view` |

Sidebar: adds **AR aging** in **Finance** area for `company.view`.

Estatell React references: `resources/js/pages/finance/city-ledger/aging.tsx`, `resources/js/pages/finance/city-ledger/companies/statement.tsx`.

## Tests

| Roommah test (`tests/feature/cityledger/`) | Estatell test | Case |
| --- | --- | --- |
| `TestCreditExposureAndCheck`, `TestCreditExposureNetAR`, `TestCreditExposureOpenFolios`, `TestCreditExposureSettlement`, `TestCreditExposureBatchAndCompanyBadges` | `CreditControlTest.php` | Open AR (`350.00`, floor `0.00`), Open folios (`2,200.00`), settle neutrality (`1,000.00`), headroom (`350.00`), check thresholds (`100.00` ok, `100.01` over by `0.01`), single-query batch parity |
| `TestCreditOverrideOnCompanyChange`, `TestCreditCheckInUsesExistingExposure`, `TestCreditBookingUsesTaxAndRollsBack`, `TestCreditGroupBookingIncludesAllUnitsAndAddOns` | `CreditControlTest.php` | Refuses over-limit company link, accepts with reason + logs `credit.overridden`, clearing company skips check, permission restricted to Owner/Manager |
| `TestArAgingAllBucketBoundaries`, `TestArAgingPartialBalanceAndCredit`, `TestArAgingCreditOnlyAndConstantQueries`, `TestArAgingPageAndExports` | `ArReportsTest.php` | All 9 boundary dates, partial credit/allocation balance (`250.00`), negative credit (`-120.00` -> `180.00`), credit-only company included / zero excluded, constant query count |
| `TestCompanyStatementAndExports`, `TestCompanyStatementEmptyRangeAndCredit` | `ArReportsTest.php`, `CityLedgerReportPagesTest.php` | Opening `800.00` -> lines -> closing `900.00`, empty range keeps opening, credit closing `-100.00`, CSV sanitization & PDF downloads, 404 isolation |
