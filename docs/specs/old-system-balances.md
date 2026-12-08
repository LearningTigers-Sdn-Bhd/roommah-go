# Old-system city ledger balances (6f)

**Scope:** Port (from [features.md](../features.md))
**Status:** Implemented for manual entry. Statement and aging views are part of [credit control](credit-control.md).

## Open questions

None. (Automated wastays migration/replay remains out of scope per Decision 46; manual old-system invoice and credit entry during the property's 60-day migration window matches Roommah's existing [opening-balances.md](opening-balances.md) and `property_settings.migration_window_days`.)

## Decisions made

- The Company Details header offers the entry dialog for live properties and active companies. Both posting actions require an open current business date, following the existing AR posting guard.
- The credit-limit warning uses net AR and positive open folio balances, matching the existing City Ledger folio warning. The dialog uses the server's credit headroom to preview the effect of the amount entered.
- Credits share the existing property-wide payment request key. A key can replay only within the same company and payment kind. A successful retry still works after the migration window closes. Invoices use the existing unique number for non-void invoices.
- The legacy credit method is seeded inactive and excluded from ordinary AR and folio payments. The backfill picks a free code if the property already uses `OLD_SYSTEM`. The system key identifies the method for posting.
- The existing invoice and receipt PDF guards already return 404 for imported records. The Payments tab and invoice pages show the imported document labels. The feature verifies the statement example's dated entries and net AR balance against the shared ledger while credit-control reporting and accounting sync ship in their own changes.

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs: `docs/15-city-ledger/05-old-system-balances.md`
- Code (read for behaviour only):
  - `app/Actions/CityLedger/AddOldSystemInvoice.php`
  - `app/Actions/CityLedger/AddOldSystemCredit.php`
- Tests (the expected results):
  - `tests/Feature/CityLedger/OldSystemBalancesTest.php`

## What changes for short-term rentals

- **No wastays replay backdoor (Decision 46):** Estatell allowed the wastays balances importer to bypass `issued_on < go_live_date`. Roommah has no wastays importer, so `issued_on < go_live_date` and `received_on < go_live_date` are enforced unconditionally.
- **Old-system payment method:** Roommah's `payments.method` already supports `'old_system'` (`2026_12_07_000050_enable_arrival_import.go`), while `payment_methods.type` currently allows `('cash', 'card', 'bank_transfer', 'e_wallet', 'ota_collected', 'direct_bill')`. Phase 6f adds `'old_system'` to `payment_methods.type`, seeds an inactive system payment method `Old system` (`system_key = 'old_system_payment'`) per property, and keeps it hidden from manual Record payment dialogs so only `AddOldSystemCredit` uses it.
- **Clashes with `AGENTS.md`:** None. Migrated invoices (`ar_invoices.migrated = true`, `folio_id = null`) and old-system credits (`ar_payments.receipt_number = null`, `reference` required, `idempotency_key` required) follow the same immutable ledger triggers and decimal money rules as 6c and 6d.

## Dependencies and Roommah files touched

- **Depends on:** 6a (`city-ledger-companies.md`), 6c (`ar-invoices.md`), 6d (`ar-payments.md`), 6e (`credit-control.md` for exposure warning in dialog and statement/aging integration), Phase 5 `property_settings.migration_window_days`.
- **Touches:**
  - `database/migrations/` (allow `'old_system'` on `payment_methods.type`, backfill inactive `old_system` payment method + transaction code for existing properties) and `database/migrations/migrations.go`
  - `models/payment_method.go` (`MethodOldSystem`)
  - `actions/access/catalogues_seed.go` (seed inactive `old_system` method on new properties)
  - `actions/ledger/old_system_city_ledger.go` (`AddOldSystemInvoice`, `AddOldSystemCredit`, `MigrationWindowOpen`)
  - `models/ar_payment.go` (`DisplayNumber()` returning `"Old system · {reference}"` when `receipt_number == nil`)
  - `handlers/cityledger/oldsysteminvoices/`, `handlers/cityledger/oldsystemcredits/`
  - `handlers/cityledger/arinvoicepdfs/` & `handlers/cityledger/arreceipts/` (return `404` for migrated invoices and receipt-less old-system credits)
  - `routes/city_ledger.go`
  - `resources/js/components/pms/city-ledger/old-system-balance-dialog.tsx` (launched from company header More actions menu)

## Behaviour

1. **Entry & visibility:** On the company page header **More actions** menu, **Add from old system** appears only when the property's migration window is open (`business_date <= first_business_date + migration_window_days`, where `migration_window_days = 0` means closed) AND the user has `folio.manual`.
2. **Add unpaid old-system invoice (`POST .../companies/{company}/old-system/invoices`, `folio.manual`):**
   - Dialog warns live if the amount would put the company over its credit limit (`"{Company} will be over its credit limit by {CUR} {overBy}."`) without blocking.
   - Inserts `ar_invoices` with `type = 'invoice'`, `folio_id = null`, `number = trimmed old number`, `issued_on < go_live_date`, `due_on >= issued_on`, `amount > 0` (at most 2 decimals), `reason = required`, `status = 'open'`, `migrated = true`.
   - Logs `city_ledger.old_invoice_added` on the company. Flashes `"Old invoice {number} added."`.
   - Immediately counts in Credit Exposure, AR Aging (by real `due_on`), and Statement of Account (labelled `"Old system · {number}"`). Never submitted to MyInvois or accounting sync (6h). Shows a **Migrated** badge; PDF endpoint returns `404`. Can be paid via normal AR payments, credited via credit notes, or voided while unallocated.
3. **Add old-system credit on account (`POST .../companies/{company}/old-system/credits`, `folio.manual`):**
   - Inserts `ar_payments` using the property's `old_system` payment method, `receipt_number = null`, `reference = trimmed old receipt number` (required), `received_on < go_live_date`, `amount > 0` (at most 2 decimals), `notes = reason`, `idempotency_key` (required; repeat returns same payment with `replayed = true`).
   - Stays unallocated as company credit; allocatable to any open invoice later and voidable while unallocated.
   - Displays as `"Old system · {reference}"` on the Payments tab and Statement; receipt PDF endpoint returns `404` (`hasReceipt = false`). Never synced to accounting (6h).
   - Logs `city_ledger.old_credit_added` on the company. Flashes `"Old credit {reference} added."`.

## Rules

Exact reference numbers from `OldSystemBalancesTest.php`:

- **Go-live date:** `2026-10-10` (first business date), current business date `2026-10-14`, `migration_window_days = 60` (open) vs `0` (closed).
- **Old invoice (`INV-2026-0912`, issued `2026-09-12`, due `2026-10-12`, amount `4,850.00`):**
  - Open AR becomes `4,850.00`, invoice balance `4,850.00`, `migrated = true`, `folio_id = null`.
  - Refusals (write & log nothing): `migration_window_closed` (`window = 0`), `company_not_available` (suspended or foreign property), `issued_after_go_live` (`issued_on = 2026-10-10`), `due_before_issue` (`issued 2026-09-12, due 2026-09-11`), `amount_invalid` (`0.00`, `10.123`), `number_taken` (matches non-void invoice; reusing a void invoice's number is allowed), `number_required` (blank).
- **Old credit (`OR-2026-0345`, received `2026-09-05`, amount `2,000.00`):**
  - `receipt_number = null`, `displayNumber = "Old system · OR-2026-0345"`, unallocated `2,000.00`.
  - Repeated `idempotency_key` replays same payment (`count = 1`).
  - Refusals: `migration_window_closed`, `company_not_available`, `date_not_before_go_live` (`2026-10-10`), `amount_invalid` (`-5.00`), `reference_required` (blank).
  - DB constraint rejects clearing `reference` when `receipt_number` is null (`CHECK (receipt_number IS NOT NULL OR reference IS NOT NULL)`).
- **Statement (`2026-09-01` to `2026-10-14`):**
  - `2026-09-05` `Old system · OR-2026-0345` `-2,000.00` (balance `-2,000.00`)
  - `2026-09-12` `Old system · INV-2026-0912` `+4,850.00` (balance `2,850.00`)
  - Closing balance `2,850.00`.
- **Permission:** `folio.manual` (Owner, Manager, Finance; Operations gets `403`, cross-property gets `404`).

## Data

- Reuses `ar_invoices` (`migrated` column from 6c) and `ar_payments` (nullable `receipt_number` with `CHECK (receipt_number IS NOT NULL OR reference IS NOT NULL)` from 6d).
- Alters `payment_methods` check constraint to include `'old_system'`.

## Pages and routes

| Action | Route | Permission |
| --- | --- | --- |
| Add old-system invoice | `POST /p/{code}/finance/city-ledger/companies/{company}/old-system/invoices` | `folio.manual` |
| Add old-system credit | `POST /p/{code}/finance/city-ledger/companies/{company}/old-system/credits` | `folio.manual` |

Estatell React reference: `resources/js/components/city-ledger/old-system-balance-dialog.tsx`.

## Tests

| Roommah test (`tests/feature/cityledger/`) | Estatell test | Case |
| --- | --- | --- |
| `TestAddOldSystemInvoiceAndRefusals` | `OldSystemBalancesTest.php` | RM `4,850.00` migrated invoice, open AR exposure, all 7 refusals, voided number reuse, PDF 404 |
| `TestAddOldSystemCreditAndIdempotency` | `OldSystemBalancesTest.php` | RM `2,000.00` credit with null receipt, idempotency replay, refusals, DB reference check, receipt PDF 404 |
| `TestOldSystemRoutesPermissionsAndNetBalance` | `OldSystemBalancesTest.php` | `folio.manual` vs Operations 403, cross-property 404, `canAddOldSystem` visibility, net AR `-2,000.00` after the old credit and `2,850.00` after the old invoice, and allocation of the credit |
