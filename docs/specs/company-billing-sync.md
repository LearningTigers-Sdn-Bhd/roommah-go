# Company billing accounting sync (6h)

**Scope:** Port (from [features.md](../features.md) — section 26)
**Status:** Implemented

## Decisions

1. Bukku only, with a `provider` column defaulting to `bukku` (decision 82).
2. Bukku customer code `RMH-{company_id}` (decision 83).

## Decisions made

- Roommah uses its existing Connection and History tabs at `/settings/accounting` and `/settings/accounting/history`. The existing `accounting.manage` permission and `AccountingIntegration` feature flag guard the new History action.
- Post-commit ledger events queue reconciliation. Queue debounce combines changes for the same property, and a cache lock serializes worker and manual runs. A busy worker retries, so a change committed during another run can still be picked up.
- The daily journal keeps the folio's direct-bill settlement and reversal. Company billing sends AR receipts for their allocated amounts. Multiple allocations from one payment to the same invoice become one Bukku link, as the provider requires unique targets.
- Live invoices go first. The sync removes voided credits and outdated receipt allocations before sending new credits and receipts. It voids parent invoices last so Bukku can release their links first.
- Bukku sends use durable claim timestamps. After an unclear create response, Roommah confirms invoices, credits and receipts by exact reference, contact, date and ready status, and confirms customers by exact customer code. If Bukku returns no match, staff see a failed sync and subsequent runs only repeat the lookup. A definite rejection allows a new create attempt. Confirmed customer and document IDs stay tied to their original Bukku destination.
- Local validation errors name the missing transaction code. Provider errors show the operation and HTTP status without recording response bodies. For contact details, the existing Bukku client uses the provider's current email and phone array fields and preserves the full Roommah customer code.
- The History tab shows the most recently updated 50 billing records. A voided document with no previous attempt has no history entry. An existing failed or pending entry remains available for reconciliation.

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs: `docs/26-accounting/02-company-billing.md`
- Code (read for behaviour only):
  - `app/Actions/Accounting/QueueCompanyBillingSync.php`
  - `app/Actions/Accounting/ReconcileCompanyBilling.php`
  - `app/Actions/CityLedger/SyncArInvoiceStatus.php`
  - `app/Actions/CityLedger/UpdateCompanyBilling.php`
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
  - `resources/js/pages/Accounting/` (Connection switch, Company billing history and **Sync now**)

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
   - Acquires a per-property lock (`accounting:billing:{property_id}`). Returns zero counts when the feature or connection is off, company billing is off, or the start date is missing.
   - **Step 1 — AR Invoices:** For each eligible invoice:
     - Not pushed yet & not void -> ensure Bukku customer (`accounting_customers`, code `RMH-{company_id}`, created once per company), push `POST sales/invoices` (status `ready`, `number2 = invoice.number`, `term_items[0].date = due_on`, `currency_code = property.currency`, single clearing-account line), store `pushed` + `external_id` + `payload_hash`.
     - Pushed & now `void` -> after reconciling linked documents, `PATCH sales/invoices/{external_id}` with status `void` and reason, store `voided` + `voided_at` + clear `external_id`.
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
| `company_digest` | `text` | `not null`, identifies the Bukku destination |
| `external_id` | `varchar(120)` | nullable until Bukku confirms the customer |
| `sent_at` | `timestamptz` | nullable, durable customer create claim |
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
| `idempotency_key` | `text` | `not null`, unique per property and provider |
| `company_digest` | `text` | `nullable` |
| `external_id` | `varchar(120)` | `nullable` |
| `external_type` | `varchar(40)` | `nullable` |
| `payload_hash` | `varchar(64)` | `nullable` |
| `error` | `text` | `nullable` |
| `attempts` | `int` | `not null default 0` |
| `sent_at` | `timestamptz` | nullable, durable document create claim |
| `pushed_at` | `timestamptz` | `nullable` |
| `void_requested_at` | `timestamptz` | nullable, preserves an unfinished provider void |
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
| Save connection (adds `push_company_billing`) | `PUT /p/{code}/settings/accounting` (existing) | `accounting.manage` + `AccountingIntegration` flag |
| Accounting history (shows daily journals + company billing docs) | `GET /p/{code}/settings/accounting/history` (existing) | `accounting.manage` + `AccountingIntegration` flag |
| Sync company billing now | `POST /p/{code}/settings/accounting/billing-sync` | `accounting.manage` + `AccountingIntegration` flag |

Estatell React references: `resources/js/pages/settings/accounting/connection.tsx`, `history.tsx`.

## Tests

| Roommah test (`tests/feature/accounting/`) | Estatell test | Case |
| --- | --- | --- |
| `TestCompanyBillingSyncInvoicesAndCreditNotes` | `CompanyBillingTest.php` | Customer once, RM `500.00` invoice tax-free to clearing account, idempotent re-run, void pushed & skip unsent void, RM `120.00` credit note applied to invoice |
| `TestCompanyBillingSyncReceiptsAndReplacements` | `CompanyBillingTest.php` | RM `300.00` allocated portion of RM `500.00` payment, receipt void & replace on allocation change (`200 -> 300`), void receipt when allocations reversed or payment voided |
| `TestCompanyBillingMappingFailuresAndExclusions`, `TestCompanyBillingRefusalDoesNotStopOtherDocuments` | `CompanyBillingTest.php` | Missing account recovery, provider refusal isolation, start date, migrated and null-receipt exclusions |
| `TestCompanyBillingSettingsAndManualSync`, `TestCompanyBillingQueuesAfterLedgerChangesOnlyWhenEnabled` | `CompanyBillingTest.php` | Feature and switch guards, route scoping, manual sync, job dispatch after ledger changes |
| `TestCompanyBillingRecoversLostCustomerAndInvoiceResponses`, `TestCompanyBillingReplacementLookupSkipsVoidedReceipt` | Roommah timeout safety | Confirmation lookup after lost create responses, including a receipt replacement with the original reference |

The tests use Bukku HTTP fakes. Verification against a Bukku staging company remains open.
