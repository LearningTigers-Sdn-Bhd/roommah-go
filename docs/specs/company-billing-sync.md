# Company billing accounting sync (6h)

**Scope:** Port (from [features.md](../features.md) — section 26)
**Status:** Draft

## Open questions

1. **Bukku-only provider scope:** Estatell supports both QNE and Bukku for company billing sync (`AccountingProvider::Qne`, `AccountingProvider::Bukku`). Roommah's daily journal accounting integration (Decision 62, [commissions-einvoice-accounting.md](commissions-einvoice-accounting.md), `integrations/bukku/`) implements **Bukku only**. Confirm that 6h implements Bukku only (keeping `provider` column defaulting to `'bukku'` so future providers stay non-breaking).
2. **Bukku customer code prefix:** Estatell creates customers with code `EST-{company_id}`. Confirm using `RMH-{company_id}` for Roommah (matching Decision 8: own brand, no Estatell references).

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs: `docs/26-accounting/02-company-billing.md`
- Code (read for behaviour only):
  - `app/Actions/Accounting/QueueCompanyBillingSync.php`
  - `app/Actions/Accounting/ReconcileCompanyBilling.php`
  - `app/Jobs/ReconcileCompanyBillingJob.php`
  - `app/Services/Accounting/BukkuGateway.php`
- Tests (the expected results):
  - `tests/Feature/Accounting/CompanyBillingTest.php`

## What changes for short-term rentals

- **Provider:** Targets Roommah's existing `integrations/bukku` gateway and `actions/accounting/` (Decision 62).
- **Clashes with `AGENTS.md` and how Roommah resolves them:**
  1. **Idempotent / timeout-safe external writes (Decision 62):** Estatell calls Bukku directly and saves the returned `external_id` afterward. Following Roommah's Decision 62 pattern for daily journals, 6h persists a `pending` row with a stable `payload_hash` and `company_digest` (`sha256(sandbox:subdomain)`) before the HTTP call and reconciles by `number2` reference lookup on ambiguous timeouts so a retry never duplicates an invoice, credit note, or receipt in Bukku.
  2. **Credentials & logging:** Reuse encrypted `accounting_connections.token_encrypted` and `subdomain_encrypted` via `crypt`; never log tokens or raw external payloads except safe error messages.
  3. **Action layer:** `actions/accounting/` sits at layer 3/4 (or calls via queued job dispatched after commit from `actions/ledger/`), avoiding import cycles between `actions/ledger` and `actions/accounting`. Specifically, city ledger actions emit an event or dispatch `jobs.ReconcileCompanyBilling` via `db.AfterCommit`, keeping `actions/ledger` free of any import of `actions/accounting`.

## Dependencies and Roommah files touched

- **Depends on:** Phase 4c Bukku accounting integration (`actions/accounting/`, `integrations/bukku/`), 6a (`city-ledger-companies.md`), 6c (`ar-invoices.md`), 6d (`ar-payments.md`).
- **Touches:**
  - `database/migrations/` (add `push_company_billing` and `company_billing_since` to `accounting_connections`; create `accounting_customers` and `accounting_documents`) and `database/migrations/migrations.go`
  - `models/accounting_connection.go`, `models/accounting_customer.go`, `models/accounting_document.go`
  - `integrations/bukku/company_billing.go` (Bukku endpoints: `POST contacts`, `POST sales/invoices`, `POST sales/credit_notes`, `POST sales/payments`, `PATCH sales/{type}/{id}` status void)
  - `actions/accounting/connection.go` (persist `push_company_billing` and first-enable `company_billing_since = prop.BusinessDate`)
  - `actions/accounting/company_billing.go` (`ReconcileCompanyBilling`)
  - `jobs/reconcile_company_billing.go` (`ReconcileCompanyBillingJob`, unique per property via `cache.Lock`)
  - `listeners/` or `actions/ledger/` (`db.AfterCommit` dispatch after `CreateArInvoiceFromFolio`, `IssueCreditNote`, `VoidArInvoice`, `RecordArPayment`, `AllocateArPayment`, `ReverseAllocation`, `VoidArPayment`)
  - `handlers/settings/accountingconnections/`, `handlers/settings/accountingsyncs/`, `handlers/settings/accountingbillingsyncs/`
  - `routes/accounting.go`, `bootstrap/app.go`
  - `resources/js/pages/Settings/Accounting.tsx` (add **Also send company invoices and payments** switch on Connection tab, Company billing documents list + **Sync now** button on History tab)

## Behaviour

1. **Clearing account double-entry invariant:**
   - The daily journal (Phase 4c) debits the city-ledger settlement (`DIRECT_BILL`) to the property's mapped clearing account and credits revenue + SST.
   - Company billing sends each AR invoice as a single **tax-free** line (`form_items[0]` with `account_id` = mapped `DIRECT_BILL` clearing account, no product, no `tax_code_id`), debiting Accounts Receivable (company customer) and crediting the clearing account — leaving clearing at `0.00` and counting revenue once.
2. **Enablement (`settings.manage` / `accounting.manage`, `AccountingIntegration` feature flag):**
   - Switch **Also send company invoices and payments** on the Connection tab requires **Push closed days automatically** (`enabled = true`).
   - First time switched on: sets `company_billing_since = prop.BusinessDate`. Toggling off and back on preserves `company_billing_since` so no documents issued during the pause are skipped.
3. **Scope of synced documents:**
   - **Included:** non-migrated AR invoices with `issued_on >= company_billing_since`, credit notes whose parent invoice was pushed, and non-void AR payments with a non-null `receipt_number` whose active allocations target pushed invoices (sent for the **allocated sum only**; unallocated credit is not sent until allocated).
   - **Excluded:** migrated invoices (`migrated = true`), documents issued before `company_billing_since`, old-system credits (`receipt_number IS NULL`), folio payments (already carried by the daily journal), and invoices voided before ever being sent (leave no `accounting_documents` row).
4. **Reconciliation order (`ReconcileCompanyBilling`, idempotent state-based sync):**
   - Acquires per-property lock (`accounting:billing:{property_id}`). Returns `nil` when feature flag is off, `enabled = false`, `push_company_billing = false`, or `company_billing_since == nil`.
   - **Step 1 — AR Invoices:** For each eligible invoice:
     - Not pushed yet & not void -> ensure Bukku customer (`accounting_customers`, code `RMH-{company_id}`, created once per company), push `POST sales/invoices` (status `ready`, `number2 = invoice.number`, `term_items[0].date = due_on`, `currency_code = property.currency`, single clearing-account line), store `pushed` + `external_id` + `payload_hash`.
     - Pushed & now `void` -> `PATCH sales/invoices/{external_id}` with status `void` and reason, store `voided` + `voided_at` + clear `external_id`.
   - **Step 2 — Credit Notes:** For each credit note whose parent invoice has a `pushed` `accounting_documents` row:
     - Not pushed & not void -> `POST sales/credit_notes` with positive `abs(amount)` clearing-account line and `link_items` applying `abs(amount)` to parent invoice `external_id`.
     - Pushed & now `void` -> `PATCH sales/credit_notes/{external_id}` status `void`.
   - **Step 3 — AR Receipts:** For each eligible AR payment, compute the active allocation payload targeting `pushed` invoices and its `payload_hash`:
     - No active allocations to pushed invoices (or payment voided): if previously `pushed`, void the old Bukku receipt (`PATCH sales/payments/{external_id}`) and mark `voided`; otherwise do nothing.
     - Active allocations exist and `payload_hash` matches current `pushed` receipt: no-op.
     - Active allocations changed (`payload_hash` differs from current `pushed` receipt): void the old Bukku receipt, then push a replacement `POST sales/payments` (`amount` = allocated sum, `deposit_items` = payment method's mapped GL account, `link_items` = allocated invoices, `number2 = payment.receipt_number`).
   - **Failure isolation:** Missing `DIRECT_BILL` GL mapping, missing payment method GL account, or a provider refusal marks that document `failed` with the error message (naming the missing transaction code) and continues processing remaining documents. Next sync retries failed documents and increments `attempts`.
5. **Triggers:**
   - Automatic: queued `ReconcileCompanyBillingJob` after commit whenever an invoice, credit note, payment, or allocation changes on a property with `push_company_billing = true`.
   - Manual: **Sync now** (`POST /p/{code}/settings/accounting/billing-sync`) runs `ReconcileCompanyBilling` immediately and flashes counts (`changed`, `failed`).

## Rules

Exact reference numbers from `CompanyBillingTest.php`:

- **Invoice push:** RM `500.00` invoice (`due_on = 2026-11-03`, `MYR`, clearing account ID `31`) -> 1 customer call (`POST /contacts`) + 1 invoice call (`POST sales/invoices`, `form_items[0] = {account_id: 31, unit_price: 500.0}`, no `tax_code_id`, `number2 = invoice.number`, `term_items[0].date = "2026-11-03"`, `currency_code = "MYR"`). Returns `{changed: 1, failed: 0}`. Second reconcile returns `{changed: 0, failed: 0}` with zero HTTP calls. Second invoice for same company makes 0 customer calls and 1 invoice call.
- **Voiding:** Voiding a pushed invoice makes 1 `PATCH` void call -> `status = voided`, `external_id = null`; second reconcile makes 0 calls. Voiding an unsent invoice makes 0 HTTP calls and creates 0 `accounting_documents` rows.
- **Credit note:** RM `-120.00` credit note (`CN-0001`, `"Goodwill"`) against pushed invoice -> `POST sales/credit_notes` with `form_items[0].unit_price = 120.0`, `link_items[0] = {target_transaction_id: invoiceExternalId, apply_amount: 120.0}`. Reconciling invoice + credit note together returns `{changed: 2, failed: 0}`.
- **Receipt (allocated portion only):** RM `500.00` AR payment with RM `300.00` allocated to pushed invoice (bank account ID `32`) -> `POST sales/payments` with `amount = 300.0`, `deposit_items[0] = {account_id: 32, amount: 300.0}`, `link_items[0] = {target_transaction_id: invoiceExternalId, apply_amount: 300.0}`, `number2 = receipt_number`.
- **Allocation change & void:** Payment allocated RM `200.00`, pushed. Adding RM `100.00` allocation -> reconcile voids old receipt (1 `PATCH`) and pushes new RM `300.00` receipt (1 `POST`), returning `{changed: 2, failed: 0}`. Reversing all allocations -> reconcile voids receipt (1 `PATCH`), `status = voided`, returning `{changed: 1, failed: 0}`.
- **Failure & recovery:** Unmapped `DIRECT_BILL` -> `{changed: 0, failed: 1}`, error mentions `DIRECT_BILL`, 0 invoice HTTP calls. After mapping `DIRECT_BILL` -> `{changed: 1, failed: 0}`, `status = pushed`, `attempts = 2`, `error = null`. Unmapped payment method bank account -> invoice pushes (`changed: 1`), receipt fails (`failed: 1`) naming the method's transaction code.
- **Exclusions:** Invoice before `company_billing_since`, migrated invoice, and old-system payment with `receipt_number = null` are skipped (`changed: 1` for only the eligible invoice).

## Data

### Alterations to `accounting_connections`

- `push_company_billing boolean not null default false`
- `company_billing_since date` (nullable)

### Table: `accounting_customers`

| Column | Type | Constraints |
| --- | --- | --- |
| `id` | `bigint` | primary key, identity |
| `property_id` | `bigint` | `not null references properties(id)` |
| `company_id` | `bigint` | `not null`, FK `(property_id, company_id) references companies(property_id, id)` |
| `provider` | `varchar(20)` | `not null default 'bukku'` |
| `external_id` | `varchar(120)` | `not null` |
| `created_at` | `timestamptz` | `not null default now()` |
| `updated_at` | `timestamptz` | `not null default now()` |

- `UNIQUE (company_id, provider)`

### Table: `accounting_documents`

| Column | Type | Constraints |
| --- | --- | --- |
| `id` | `bigint` | primary key, identity |
| `property_id` | `bigint` | `not null references properties(id)` |
| `ar_invoice_id` | `bigint` | `nullable`, FK `(property_id, ar_invoice_id) references ar_invoices(property_id, id)` |
| `ar_payment_id` | `bigint` | `nullable`, FK `(property_id, ar_payment_id) references ar_payments(property_id, id)` |
| `provider` | `varchar(20)` | `not null default 'bukku'` |
| `kind` | `varchar(20)` | `not null check (kind in ('invoice', 'credit_note', 'receipt'))` |
| `status` | `varchar(20)` | `not null check (status in ('pending', 'pushed', 'failed', 'voided'))` |
| `company_digest` | `text` | `nullable` |
| `external_id` | `varchar(120)` | `nullable` |
| `external_type` | `varchar(40)` | `nullable` |
| `payload_hash` | `varchar(64)` | `nullable` |
| `error` | `text` | `nullable` |
| `attempts` | `int` | `not null default 0` |
| `pushed_at` | `timestamptz` | `nullable` |
| `voided_at` | `timestamptz` | `nullable` |
| `created_at` | `timestamptz` | `not null default now()` |
| `updated_at` | `timestamptz` | `not null default now()` |

- `CREATE UNIQUE INDEX accounting_documents_invoice_unique ON accounting_documents(ar_invoice_id, provider) WHERE ar_invoice_id IS NOT NULL`
- `CREATE UNIQUE INDEX accounting_documents_payment_unique ON accounting_documents(ar_payment_id, provider) WHERE ar_payment_id IS NOT NULL`
- `CHECK ((ar_invoice_id IS NOT NULL) <> (ar_payment_id IS NOT NULL))`

### Enums and allowed transitions

- `AccountingDocumentKind`: `invoice`, `credit_note`, `receipt`.
- `AccountingDocumentStatus`: `pending`, `pushed` ("Sent"), `failed`, `voided`.
  - Allowed transitions: `pending -> pushed | failed`, `failed -> pending | pushed | voided`, `pushed -> voided | pending` (receipt replacement after void), `voided -> pending` (receipt re-allocated after void).

## Pages and routes

| Action | Route | Permission |
| --- | --- | --- |
| Save connection (adds `push_company_billing`) | `PUT /p/{code}/settings/accounting/connection` (existing) | `accounting.manage` + `AccountingIntegration` flag |
| Accounting history (shows daily journals + company billing docs) | `GET /p/{code}/settings/accounting` (existing) | `accounting.manage` + `AccountingIntegration` flag |
| Sync company billing now | `POST /p/{code}/settings/accounting/billing-sync` | `accounting.manage` + `AccountingIntegration` flag |

Estatell React references: `resources/js/pages/settings/accounting/connection.tsx`, `history.tsx`.

## Tests

| Roommah test (`tests/feature/accounting/`) | Estatell test | Case |
| --- | --- | --- |
| `TestCompanyBillingSyncInvoicesAndCreditNotes` | `CompanyBillingTest.php` | Customer once, RM `500.00` invoice tax-free to clearing account, idempotent re-run, void pushed & skip unsent void, RM `120.00` credit note applied to invoice |
| `TestCompanyBillingSyncReceiptsAndReplacements` | `CompanyBillingTest.php` | RM `300.00` allocated portion of RM `500.00` payment, receipt void & replace on allocation change (`200 -> 300`), void receipt when allocations reversed or payment voided |
| `TestCompanyBillingFailuresExclusionsAndQueue` | `CompanyBillingTest.php` | Missing `DIRECT_BILL` mapping fails & recovers (`attempts = 2`), missing payment bank account, provider refusal isolation, start date / migrated / null-receipt exclusions, feature/switch guards, job dispatch after city ledger actions |
