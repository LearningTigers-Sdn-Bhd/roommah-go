# AR payments and allocation (6d)

**Scope:** Port (from [features.md](../features.md))
**Status:** Implemented

## Decisions made

- Roommah's day-to-day journal posts the folio's direct-bill settlement and its reversal (decision 85). AR receipts belong to company billing, which sends allocated amounts against the company's invoices. The billing sync queue and portal slip acceptance follow in [company billing sync](company-billing-sync.md) and [company portal](company-portal.md). The Payments tab shows the empty slips section until the portal ships.
- The credit warning uses net AR plus positive open folio balances. Live invoice and credit note amounts minus live payments give the same net AR as open invoice balances minus unallocated credit, because allocations reduce both sides by the same amount. Credit notes, invoice void guards and invoice detail use the individual allocation-aware invoice balance.
- Auto-allocation and manual allocation lock target invoices by ID, then read balances before deciding allocations. Auto-allocation applies money by due date and ID. Credit note issuance takes its company foreign-key lock before locking the invoice. A transaction lock on the property's idempotency key serializes submissions for different companies, so a cross-company replay returns a form error.
- The composite payment method foreign key uses a unique index on `payment_methods(property_id, id)`. The existing staff-addable method types are Cash, Card, Bank transfer and E-wallet.
- The Payments tab paginates payment history. The allocation form has its own route so it can show repeating invoice fields, and the same page offers Allocate to oldest invoices. Roommah uses typed domain errors and field-level validation messages. Voiding payments and reversing allocations respect the existing support-session money correction setting.
- The duplicate check uses a folio posting date for a folio payment and the received date for an AR payment. Roommah finds booking-associated companies via the stay group and prefers a folio receipt when both sources match on the same date. A voided receipt PDF keeps its original receipt number and displays a VOID label.

## Open

Company billing sync and payment slip acceptance ship in their own releases. Old-system credits can use the schema's receipt-less records once [old-system balances](old-system-balances.md) ships.

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs: `docs/15-city-ledger/03-ar-payments.md`
- Code (read for behaviour only):
  - `app/Actions/CityLedger/RecordArPayment.php`
  - `app/Actions/CityLedger/AllocateArPayment.php`
  - `app/Actions/CityLedger/AutoAllocateArPayment.php`
  - `app/Actions/CityLedger/ReverseAllocation.php`
  - `app/Actions/CityLedger/VoidArPayment.php`
  - `app/Actions/CityLedger/ArPaymentResult.php`
  - `app/Services/CityLedger/ArPaymentBalance.php`
  - `app/Services/CityLedger/FolioPaymentReferences.php`
- Tests (the expected results):
  - `tests/Feature/CityLedger/ArPaymentTest.php`
  - `tests/Feature/CityLedger/ArAllocationReversalTest.php`
  - `tests/Feature/CityLedger/ArPaymentPagesTest.php`
  - `tests/Feature/CityLedger/ArPaymentReferenceCheckTest.php`

## What changes for short-term rentals

- **Clashes with `AGENTS.md` and how Roommah resolves them:**
  1. **Immutable ledger vs write-once void/reversal columns:** `ar_payments` and `ar_allocations` are never deleted and their money, date, company, method, and receipt fields are never edited. Only write-once void columns (`voided_at`, `voided_by`) on `ar_payments` and write-once reversal columns (`reversed_at`, `reversed_by`, `reversal_reason`) on `ar_allocations` may transition from `NULL` to non-`NULL`, enforced by Postgres `BEFORE UPDATE OR DELETE` triggers (matching Roommah's existing `payments` table pattern).
  2. **No stored balances:** Invoice balance (`amount + non-void credit notes - active allocations`), payment unallocated amount (`amount - active allocations`, `0.00` when voided), and company AR balance (`sum(open invoice balances) - sum(unallocated payments)`) are always derived from the ledger in constant query count.
  3. **Receipt series (Decision 22):** `RecordArPayment` draws from `core.NextFinancialDocumentNumber(ctx, prop, "payments")` (`RCP-{CODE}-00001`), keeping folio receipts and AR receipts in one gapless series per property.
  4. **Closed/auditing business date guard (Decision 27):** `RecordArPayment` calls `EnsureBusinessDateOpen`, refusing closed or auditing dates.
  5. **PDF receipt (Decisions 64 & 68):** Rendered on demand via `integrations/pdfdoc` (`gopdf`), never `dompdf`.
- **Payment slips integration:** Company payment slips uploaded from the portal (`payment_proofs`, `AcceptCompanyPaymentSlip`) are specified in [company-portal.md](company-portal.md) (6g) and build directly on `RecordArPayment`, `AllocateArPayment`, and `AutoAllocateArPayment`.

## Dependencies and Roommah files touched

- **Depends on:** 6a (`city-ledger-companies.md`), 6c (`ar-invoices.md`), Phase 1 payment methods (`payment_methods`).
- **Touches:**
  - `database/migrations/` (create `ar_payments` and `ar_allocations` with immutability triggers, grant `city-ledger.payment` and `city-ledger.allocate`) and `database/migrations/migrations.go`
  - `models/ar_payment.go`, `models/ar_allocation.go`, `models/role.go`
  - `actions/ledger/ar_payments.go`, `actions/ledger/ar_allocations.go`, `actions/ledger/ar_reference_check.go`
  - `actions/ledger/ar_invoice_balance.go` & `actions/ledger/ar_invoices.go` (include active `ar_allocations` in invoice balance and void check)
  - `integrations/pdfdoc/ar_receipt.go`
  - `handlers/cityledger/arpayments/`, `handlers/cityledger/arallocations/`, `handlers/cityledger/arallocationreversals/`, `handlers/cityledger/arpaymentvoids/`, `handlers/cityledger/arpaymentreferences/`, `handlers/cityledger/arreceipts/`
  - `routes/city_ledger.go`
  - `resources/js/pages/Finance/CityLedger/Companies/Payments.tsx` (Company › Payments tab) and allocations section on `Invoices/Show.tsx`

## Behaviour

1. **Record AR payment (`city-ledger.payment`):**
   - Locks the company row `FOR UPDATE`. Checks `idempotency_key` first: replay for the same company returns the existing payment without writing or logging; replay across companies is refused.
   - Validates open business date, active property payment method excluding `ota_collected`, `direct_bill`, `online`, and `old_system`, positive amount (at most 2 decimals), required reference when `method.requires_reference`, and `received_on <= business_date` (defaults to `business_date`).
   - Inserts `ar_payments` with a receipt number from `"payments"` sequence, logs `ar_payment.recorded` on the company.
   - If `allocate = true` (default tick in the dialog), calls `AutoAllocateArPayment` inside the same transaction.
2. **Duplicate reference warning (`POST .../payments/reference-check`, `city-ledger.payment`):**
   - Non-blocking read-only check (POST body so bank references never enter URLs/logs), debounced 300ms when the selected method requires a reference and input is non-blank.
   - Matches exact trimmed case-insensitive reference against:
     - Completed non-refund folio payments on any folio the company pays or any folio of a booking linked to the company: `"Reference {ref} was already recorded on folio {folio} (receipt {rcp}) on {date}. Check it is not the same money before you record it."`
     - Non-void AR payments of the company: `"Reference {ref} was already recorded as AR payment {rcp} on {date}. Check it is not the same money before you record it."`
     - Multiple matches name the oldest and append `", and {n} more."`.
3. **Allocate AR payment (`city-ledger.allocate`):**
   - Locks the payment, then locks all target invoices in ascending `id` order to prevent deadlocks.
   - Validates payment is not voided, amounts map is non-empty, every invoice belongs to the same property and company with `type = 'invoice'` and `status <> 'void'`, every amount is positive with <= 2 decimals and `<= invoiceBalance`, and sum of amounts `<= paymentUnallocated`.
   - All lines save or none. Updates each settled invoice (`balance == 0`) to `settled`, logs `ar_payment.allocated` on the company.
4. **Auto-allocate AR payment (`city-ledger.allocate` / called by `RecordArPayment`):**
   - Allocates available unallocated balance across the company's Open invoices ordered by `due_on ASC, id ASC`. Any remainder stays on the payment as unallocated company credit.
5. **Reverse allocation (`city-ledger.allocate`):**
   - Requires non-blank `reason`. Sets `reversed_at`, `reversed_by`, `reversal_reason` once. Reopens the invoice to `open` if it was `settled` and now has balance `> 0`. Logs `ar_allocation.reversed` on the company.
6. **Void AR payment (`city-ledger.payment`):**
   - Allowed only when not already voided and zero active (unreversed) allocations exist. Sets `voided_at` and `voided_by` once. Logs `ar_payment.voided` on the company.
7. **Company › Payments tab & Receipt PDF (`company.view`):**
   - Lists payments (receipt number, date, method, reference, amount, unallocated, status badge, actions: Allocate, Receipt PDF, View slip when from 6g slip, Void) and a **Payment slips** section (populated in 6g).
   - Receipt PDF renders on demand via `gopdf` with letterhead, company name, `"Received against the city ledger"`, method, reference, date, amount, and receiver name. Returns `404` for payments with null `receipt_number` (old-system credit from 6f).

## Rules

Exact reference numbers from `ArPaymentTest.php` and `ArAllocationReversalTest.php`:

- **Record payment:** RM `500.00` recorded -> unallocated `500.00`. Same `idempotency_key` replays same payment (`replayed = true`). `received_on = business_date - 3d` succeeds; `business_date + 1d` refuses `date_in_future`. Refusals: `0` / `1.005` / `abc` (`amount_invalid`), unknown/inactive/foreign/`direct_bill`/`ota_collected`/`online` method (`method_not_available`), blank reference when required (`reference_required`), no open business date (`no_business_date`).
- **Manual allocation:** RM `500.00` payment allocated RM `300.00` to Invoice 1 (RM `300.00`) and RM `150.00` to Invoice 2 (RM `400.00`) -> Invoice 1 `settled` (`0.00`), Invoice 2 `open` (`250.00`), payment unallocated `50.00`.
- **Allocation refusals (atomic, zero rows written):** RM `100.01` on RM `100.00` invoice (`exceeds_invoice_balance`), RM `150.00 + 60.00` on RM `200.00` payment (`exceeds_unallocated`), `0` or empty map (`amount_invalid`), unknown/foreign-company/void invoice (`invoice_not_allocatable`), voided payment (`payment_not_allocatable`).
- **Auto-allocation order:** Open invoices: `2026-12-01` (RM `300.00`), `2026-11-01` #1 (RM `200.00`), `2026-11-01` #2 (RM `100.00`), plus void `2026-10-01` (RM `100.00`). Payment RM `450.00` fills `200.00` (`0.00`), `100.00` (`0.00`), and `150.00` of newer (`150.00` left, unallocated `0.00`). Next payment RM `1,000.00` settles remaining `150.00` and leaves `850.00` unallocated credit.
- **Record with `allocate = true`:** RM `200.00` against RM `120.00` invoice -> `1` allocation, invoice `0.00`, unallocated `80.00`. Next RM `10.00` with no open invoices -> `0` allocations, unallocated `10.00`.
- **Reversal and void:** RM `300.00` payment fully allocated to RM `300.00` invoice (`settled`). Reversing with `"Wrong invoice"` reopens invoice (`300.00`) and restores unallocated `300.00`, allowing either re-allocation or voiding the payment (`unallocated = 0.00`). Reversing without reason (`reason_required`) or twice (`already_reversed`), and voiding with active allocations (`payment_has_allocations`) or twice (`already_void`) are refused.
- **Permissions:**

| Permission | Allows | Default roles |
| --- | --- | --- |
| `city-ledger.payment` | Record AR payment, check reference, void AR payment | Owner, Manager, Finance |
| `city-ledger.allocate` | Allocate AR payment, auto-allocate, reverse allocation | Owner, Manager, Finance |

## Data

### Table: `ar_payments`

| Column | Type | Constraints |
| --- | --- | --- |
| `id` | `bigint` | primary key, identity |
| `property_id` | `bigint` | `not null references properties(id)` |
| `company_id` | `bigint` | `not null`, FK `(property_id, company_id) references companies(property_id, id)` |
| `payment_method_id` | `bigint` | `not null`, FK `(property_id, payment_method_id) references payment_methods(property_id, id)` |
| `amount` | `numeric(12,2)` | `not null check (amount > 0)` |
| `received_on` | `date` | `not null` |
| `reference` | `varchar(100)` | `nullable` |
| `notes` | `text` | `nullable` |
| `receipt_number` | `varchar(60)` | `nullable` (non-null for normal AR payments; null only for 6f old-system credit) |
| `idempotency_key` | `varchar(120)` | `not null` |
| `received_by` | `bigint` | `not null references users(id)` |
| `voided_at` | `timestamptz` | `nullable` |
| `voided_by` | `bigint` | `nullable references users(id)` |
| `created_at` | `timestamptz` | `not null default now()` |
| `updated_at` | `timestamptz` | `not null default now()` |

Constraints & triggers:
- `UNIQUE (property_id, id)`
- `CREATE UNIQUE INDEX ar_payments_receipt_unique ON ar_payments(property_id, receipt_number) WHERE receipt_number IS NOT NULL`
- `UNIQUE (property_id, idempotency_key)`
- `CHECK (receipt_number IS NOT NULL OR reference IS NOT NULL)`
- `CHECK ((voided_at IS NULL) = (voided_by IS NULL))`
- Postgres trigger `ar_payments_immutable_guard`: blocks `DELETE`, blocks editing any column except `voided_at`, `voided_by`, `updated_at`, and blocks changing `voided_at` once set.

### Table: `ar_allocations`

| Column | Type | Constraints |
| --- | --- | --- |
| `id` | `bigint` | primary key, identity |
| `property_id` | `bigint` | `not null references properties(id)` |
| `ar_payment_id` | `bigint` | `not null`, FK `(property_id, ar_payment_id) references ar_payments(property_id, id)` |
| `ar_invoice_id` | `bigint` | `not null`, FK `(property_id, ar_invoice_id) references ar_invoices(property_id, id)` |
| `amount` | `numeric(12,2)` | `not null check (amount > 0)` |
| `created_by` | `bigint` | `not null references users(id)` |
| `reversed_at` | `timestamptz` | `nullable` |
| `reversed_by` | `bigint` | `nullable references users(id)` |
| `reversal_reason` | `varchar(500)` | `nullable` |
| `created_at` | `timestamptz` | `not null default now()` |
| `updated_at` | `timestamptz` | `not null default now()` |

Constraints & triggers:
- `CHECK ((reversed_at IS NULL AND reversed_by IS NULL AND reversal_reason IS NULL) OR (reversed_at IS NOT NULL AND reversed_by IS NOT NULL AND length(btrim(reversal_reason)) > 0))`
- Postgres trigger `ar_allocations_immutable_guard`: blocks `DELETE`, blocks editing any column except `reversed_at`, `reversed_by`, `reversal_reason`, `updated_at`, and blocks changing `reversed_at` once set.

## Pages and routes

| Page / Action | Route | Permission |
| --- | --- | --- |
| Company Payments tab | `GET /p/{code}/finance/city-ledger/companies/{company}/payments` | `company.view` |
| Record payment | `POST /p/{code}/finance/city-ledger/companies/{company}/payments` | `city-ledger.payment` |
| Duplicate reference check | `POST /p/{code}/finance/city-ledger/companies/{company}/payments/reference-check` | `city-ledger.payment` |
| Allocation form | `GET /p/{code}/finance/city-ledger/companies/{company}/payments/{payment}/allocations/create` | `city-ledger.allocate` |
| Auto-allocate payment | `POST /p/{code}/finance/city-ledger/companies/{company}/payments/{payment}/auto-allocations` | `city-ledger.allocate` |
| Allocate payment | `POST /p/{code}/finance/city-ledger/companies/{company}/payments/{payment}/allocations` | `city-ledger.allocate` |
| Reverse allocation | `POST /p/{code}/finance/city-ledger/companies/{company}/payments/{payment}/allocations/{allocation}/reverse` | `city-ledger.allocate` |
| Void payment | `POST /p/{code}/finance/city-ledger/companies/{company}/payments/{payment}/void` | `city-ledger.payment` |
| Receipt PDF | `GET /p/{code}/finance/city-ledger/companies/{company}/payments/{payment}/receipt` | `company.view` |

Estatell React references: `resources/js/pages/finance/city-ledger/companies/payments.tsx`, `resources/js/components/city-ledger/record-ar-payment-dialog.tsx`, `allocate-ar-payment-dialog.tsx`.

## Tests

| Roommah test (`tests/feature/cityledger/`) | Estatell test | Case |
| --- | --- | --- |
| `TestRecordArPaymentAndIdempotency`, `TestRecordArPaymentRefusals` | `ArPaymentTest.php` | RM 500.00 record, shared receipt series, idempotency replay, backdated ok / future refused, method & amount refusals |
| `TestAllocateArPayment`, `TestAllocateArPaymentRefusesWholeBatch`, `TestAutoAllocateArPaymentInDueDateOrder`, `TestRecordArPaymentWithAutoAllocate` | `ArPaymentTest.php` | Manual split (`300 + 150` leaving `50`), atomic refusal checks, auto-allocate oldest-due-first (`200, 100, 150`, then `150 + 850 credit`), record-with-allocate (`200` on `120` leaving `80`) |
| `TestReverseAllocationAndVoidArPayment` | `ArAllocationReversalTest.php` | Reverse RM 300.00 reopens settled invoice, re-allocate succeeds, void payment after reversal succeeds, refuses void with active allocation / missing reason / double reverse / double void |
| `TestArPaymentPagesAndReceipt`, `TestArPaymentPermissionsAndRouteScopes`, `TestArPaymentPagesUseConstantQueries`, `TestArPaymentReferenceWarning` | `ArPaymentPagesTest.php`, `ArPaymentReferenceCheckTest.php` | Payments tab constant queries, folio & AR reference duplicate warnings (case-insensitive, excludes refunds & voided), receipt PDF, permissions & 404 isolation |
