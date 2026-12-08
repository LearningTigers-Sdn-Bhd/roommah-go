# AR invoices and credit notes (6c)

**Scope:** Port (from [features.md](../features.md))
**Status:** Implemented

## Decisions

1. AR invoice voiding and Void invoice and reopen follow the rules this spec describes, including the refusal while a MyInvois submission locks the folio (decision 78).
2. Credit notes are numbered `CN-{CODE}-00001` via `core.NextFinancialDocumentNumber`, with a `credit_note_prefix` print setting defaulting to `CN` (decision 79).

## Decisions made

- A settlement line identifies its AR invoice with `source_type = 'city_ledger'` and `source_id = ar_invoices.id`. Its reversal keeps the same source and points to the original line. The daily journal maps both to the property's `DIRECT_BILL` transaction code, including on Master and Third-party folios (decision 85).
- The warning uses the company's net outstanding AR and positive open folio balances. Settlement can proceed above the credit limit (decision 86).
- The invoice is inserted inside the settlement transaction before its folio line so the immutable line can carry the invoice ID. Readers see both when the transaction commits. The settlement line also marks which folio lines were present at issue time, including for a void invoice after reissue. The detail page retains charge reversals in ledger order. PDFs omit reversed pairs.
- AR writes require the property's current `business_dates` row and reject a missing row, as in Estatell. Roommah's general ledger date guard still handles auditing and closed dates.
- After a standalone invoice void, staff can reopen the folio. The old settlement line must be reversed before the folio can close or settle again. The combined action reverses it automatically.
- The Group folios page holds the actions for Master and Third-party folios. The AR detail page handles credit notes. PDFs use Roommah's existing print settings and always show the amount in words. A non-migrated invoice with no folio keeps Estatell's summary-only PDF.

## Related specifications

- [Send to City ledger after group check-out](group-checkout-city-ledger.md) uses the same settlement inside group check-out.
- [AR payments and allocation](ar-payments.md) covers allocation-aware balances, allocation history and invoice void guards. See also [credit control](credit-control.md) and [company billing sync](company-billing-sync.md).

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs: `docs/15-city-ledger/02-ar-invoices.md`
- Code (read for behaviour only):
  - `app/Actions/CityLedger/SettleToCityLedger.php`
  - `app/Actions/CityLedger/CreateArInvoiceFromFolio.php`
  - `app/Actions/CityLedger/IssueCreditNote.php`
  - `app/Actions/CityLedger/VoidArInvoice.php`
  - `app/Actions/CityLedger/SyncArInvoiceStatus.php`
  - `app/Actions/CityLedger/ArInvoiceResult.php`
  - `app/Actions/Folio/VoidInvoiceAndReopen.php`
  - `app/Services/CityLedger/ArInvoiceBalance.php`
  - `app/Services/CityLedger/ArInvoiceDetail.php`
  - `app/Services/CityLedger/ArInvoicePrinter.php`
- Tests (the expected results):
  - `tests/Feature/CityLedger/SettleToCityLedgerTest.php`
  - `tests/Feature/CityLedger/ArCreditNoteTest.php`
  - `tests/Feature/CityLedger/ArInvoicePagesTest.php`
  - `tests/Feature/CityLedger/ArInvoicePdfTest.php`

## What changes for short-term rentals

- **Clashes with `AGENTS.md` and how Roommah resolves them:**
  1. **Immutable ledger vs `ar_invoices.status` updates:** Estatell updates `ar_invoices.status` between `open`, `settled`, and `void` (`SyncArInvoiceStatus`). In Roommah:
     - All financial and identity columns on `ar_invoices` (`property_id`, `company_id`, `folio_id`, `credit_for_invoice_id`, `type`, `number`, `issued_on`, `due_on`, `amount`, `reason`, `migrated`, `created_by`) are **strictly immutable** after insert, enforced by a Postgres `BEFORE UPDATE OR DELETE` trigger (no deletes; no edits to money, company, folio, or dates).
     - `paid_amount` and `outstanding_amount` are **never stored**. This release computes balance as `amount + sum(non-void credit notes)`. Once 6d ships, subtract active allocations as well.
     - `status` (`open`, `settled`, `void`) is allowed to transition only via locked ledger actions (`open <-> settled` synced from exact zero balance inside the transaction; `open -> void` terminal, never un-voided), preserving partial unique indexes `WHERE status <> 'void'`.
  2. **Closed/auditing business date guard (Decision 27):** All writes (`SettleToCityLedger`, `IssueCreditNote`, `VoidInvoiceAndReopen`) call `EnsureBusinessDateOpen`, refusing both `closed` and `auditing` business dates.
  3. **Document numbering (Decision 22):** AR invoices reuse `folios.invoice_number` (`INV-{CODE}-00001`). Credit notes draw from `core.NextFinancialDocumentNumber(ctx, prop, "credit_notes")` (`CN-{CODE}-00001`).
  4. **PDF library (Decisions 64 & 68):** AR invoice and credit note PDFs render on demand via `integrations/pdfdoc` (`github.com/signintech/gopdf`), never `dompdf`, embedding Geist fonts and property letterhead.
  5. **E-invoicing lock:** Roommah already ships MyInvois (`actions/ledger/einvoice_folio_lock.go`). `VoidInvoiceAndReopen` checks the e-invoice folio lock before voiding/reopening.
  6. **Unit terminology & group folios:** Master and ThirdParty folios in Roommah attach to `stay_groups` (`master_stay_group_id`, `third_party_stay_group_id`). In-house unit checks inspect `stays` belonging to that `stay_group_id` with `status = 'checked_in'`, naming units (`"Unit 103 is still in-house. Check out all units first."`).

## Dependencies and Roommah files touched

- **Depends on:** 6a (`city-ledger-companies.md`) and the folio, routing, and business date actions in `actions/ledger/`. The subsequent AR payments, credit control and billing sync releases build on these invoices.
- **Touches:**
  - `database/migrations/` (create `ar_invoices` with immutability trigger, grant `city-ledger.invoice` and `city-ledger.credit-note`, add `credit_note_prefix` to `property_print_settings`) and `database/migrations/migrations.go`
  - `models/ar_invoice.go`, `models/role.go`, `models/property_print_setting.go`
  - `actions/core/property_print.go` (support `"credit_notes"` document sequence)
  - `actions/ledger/folios.go` (extend `CloseFolioByID` for Master/ThirdParty folios; guard `ReopenFolio` against non-void AR invoices; add `VoidInvoiceAndReopen` for settled city-ledger folios)
  - `actions/ledger/ar_invoices.go`, `actions/ledger/ar_credit_notes.go`, `actions/ledger/ar_invoice_balance.go` (layer 2, so `folios.go` and `stay_company.go` can query non-void AR invoices without import cycles)
  - `actions/ledger/stay_company.go` (refuse changing company when Master folio has a non-void AR invoice: `master_has_ar_invoice`)
  - `integrations/pdfdoc/ar_invoice.go`
  - `handlers/cityledger/arinvoices/`, `handlers/cityledger/arcreditnotes/`, `handlers/cityledger/arinvoicevoids/`, `handlers/cityledger/arinvoicepdfs/`, `handlers/folio/cityledgersettlements/`, `handlers/folio/invoicevoids/`
  - `routes/city_ledger.go`, `routes/staff_navigation.go`
  - `resources/js/pages/Finance/CityLedger/Invoices/Index.tsx`, `Show.tsx` and `resources/js/components/pms/city-ledger/`

## Behaviour

1. **Settle to City ledger (`city-ledger.invoice`):**
   - Available on an Open folio (`master` or `third_party`) whose `payer_company_id` is an Active company with `direct_bill_enabled = true` and balance `> 0.00`.
   - Confirmation names the company and amount. If the company is over its credit limit, displays an informational alert (`"{Company} is over its credit limit by {CUR} {overBy}. The invoice is still issued."`) with no override reason.
   - In one transaction under a `FOR UPDATE` lock on the folio:
     1. Validates all preconditions before any write (returns refusal without writing/logging if any fails).
     2. Assigns `folios.invoice_number` if null and inserts the open invoice with that number, the business date as `issued_on`, payment terms added to `due_on` (same day if null), and the folio balance as `amount`.
     3. Posts one negative payment-kind `folio_lines` row for `-balance` on the open business date. It uses `source_type = 'city_ledger'`, `source_id = invoice.id`, and `idempotency_key = "city-ledger:{folio_id}:{n}"`, where `n` is one plus the number of earlier settlement lines. It creates no guest payment or receipt.
     4. Closes the folio and logs `ar_invoice.created` on the company.
2. **Reopen guard & late charges:**
   - `ReopenFolio` refuses any folio with a non-void AR invoice (`folio_has_ar_invoice`).
   - Late charges after settlement cannot post to the settled folio; staff create a third-party folio for the company, route/post the charge, and settle it as a separate AR invoice.
3. **Issue credit note (`city-ledger.credit-note`):**
   - Dialog on the AR invoice page (shown on every non-void invoice), with the remaining balance and any credit notes that explain a zero balance.
   - Creates a negative `ar_invoices` row (`type = 'credit_note'`, `credit_for_invoice_id = invoice.id`, `folio_id = null`, `due_on = null`, `amount = -credit`, `status = 'settled'`, `reason = required`, `number = CN-...`), updates the parent invoice to `settled` when its balance reaches `0.00`, and logs `ar_invoice.credit_note_issued` on the company.
4. **Void AR invoice or credit note (`city-ledger.invoice` for invoice, `city-ledger.credit-note` for credit note):**
   - Invoice: allowed only when `status = 'open'` and there are no live credit notes. The allocation check follows with 6d. Setting `status = 'void'` frees its number and `folio_id` partial unique indexes and leaves the folio closed.
   - Credit note: sets `status = 'void'`. If parent invoice was `settled` and its calculated balance is now `> 0.00`, returns parent to `open`.
   - Logs `ar_invoice.voided` on the company.
5. **Void invoice and reopen (on settled folio):**
   - In one transaction: verifies no active MyInvois lock, voids the live AR invoice (refusing if live credit notes exist and listing them in the dialog), reopens the folio, and inserts a reversal line (`reversal_of_id`) for the settlement so the folio balance returns to owed. Settling again creates a new AR invoice with the same `invoice_number` and key `city-ledger:{folio_id}:2`.
6. **Invoices list, detail page, and PDF (`company.view`):**
   - List (`GET .../finance/city-ledger/invoices`): newest first, search by number or company, filter by type and status. Overdue Open invoices (`business_date > due_on`) highlight due date in danger tone.
   - Detail (`GET .../finance/city-ledger/invoices/{invoice}`): header, totals (amount, credit notes, balance), read-only folio lines (excluding settlement lines and their reversals by `source_type`), credit notes list, Download PDF, Issue credit note, Void. Allocation details follow in 6d.
   - PDF (`GET .../invoices/{invoice}/pdf`): on-demand `gopdf` document with letterhead, `Bill to` (printing country only when street/postcode/city set), grouped unit/guest lines, tax summary, "Paid at the property" pre-settlement guest payments, **Amount due** (`ar_invoices.amount`), amount in words, property bank accounts & payment notes. Void documents are stamped `VOID`. Migrated invoices (no folio) return `404` on PDF (see 6f).

## Rules

Exact reference numbers from `SettleToCityLedgerTest.php` and `ArCreditNoteTest.php`:

- **Settle:** RM `100.00` charge on Master folio, 30-day terms -> `DIRECT_BILL` line `-100.00` with key `city-ledger:{folio_id}:1`, AR invoice `+100.00`, `due_on = issued_on + 30d`. Null terms -> `due_on = issued_on`.
- **Settle refusals (write & log nothing):** `folio_not_open`, `units_in_house` (Master folio only; ThirdParty settles RM `40.00` while in-house), `folio_receives_scheduled_charges` (when live units still route unposted scheduled charges to the folio), `no_company_payer`, `direct_bill_not_allowed` (suspended or `direct_bill_enabled = false`), `nothing_to_settle` (balance `<= 0`), `no_business_date` / `business_date_auditing`.
- **Over credit limit:** Company with limit RM `10.00` and RM `600.00` open AR still settles RM `100.00` without refusal and logs zero `credit.overridden` events. Company with limit RM `500.00`, RM `500.00` open AR, and RM `100.00` open folio shows settle warning: `"Acme Sdn Bhd is over its credit limit by MYR 100.00. The invoice is still issued."`.
- **Void and reopen + re-settle:** Void RM `100.00` settled folio -> reversal line `+100.00` -> folio balance RM `100.00` -> add RM `20.00` charge -> re-settle -> new AR invoice with same invoice number, amount RM `120.00`, key `city-ledger:{folio_id}:2`; original invoice is `void`.
- **Credit notes:** On RM `500.00` invoice:
  - Credit RM `100.00` (`"Wrong rate"`) -> note stored `-100.00`, status `settled`, invoice balance `400.00`, status `open`.
  - Credit RM `200.00` then RM `300.00` -> consecutive numbers, invoice balance `0.00`, status `settled`.
  - Refusals: `500.01` (`credit_exceeds_balance`), `0` / `1.005` / `abc` (`amount_invalid`), blank reason (`reason_required`), void invoice or credit note (`not_an_open_invoice`), no business date (`no_business_date`).
  - Voiding a RM `500.00` full credit note reopens the invoice to `open` with balance `500.00`, allowing a new RM `500.00` credit note.
- **Permissions:**

| Permission | Allows | Default roles |
| --- | --- | --- |
| `company.view` | View invoices list, detail, PDF | Owner, Manager, Operations, Finance |
| `city-ledger.invoice` | Settle to city ledger, void AR invoice, void invoice and reopen | Owner, Manager, Finance |
| `city-ledger.credit-note` | Issue and void credit notes | Owner, Manager, Finance |

## Data

### Table: `ar_invoices`

| Column | Type | Constraints |
| --- | --- | --- |
| `id` | `bigint` | primary key, identity |
| `property_id` | `bigint` | `not null references properties(id)` |
| `company_id` | `bigint` | `not null`, FK `(property_id, company_id) references companies(property_id, id)` |
| `folio_id` | `bigint` | `nullable`, FK `(property_id, folio_id) references folios(property_id, id)` |
| `credit_for_invoice_id` | `bigint` | `nullable`, FK `(property_id, company_id, credit_for_invoice_id)` references the corresponding invoice identity |
| `type` | `varchar(20)` | `not null check (type in ('invoice', 'credit_note'))` |
| `number` | `varchar(60)` | `not null` |
| `issued_on` | `date` | `not null` |
| `due_on` | `date` | `nullable` |
| `amount` | `numeric(12,2)` | `not null` |
| `reason` | `text` | `nullable` |
| `status` | `varchar(20)` | `not null check (status in ('open', 'settled', 'void'))` |
| `migrated` | `boolean` | `not null default false` |
| `created_by` | `bigint` | `not null references users(id)` |
| `created_at` | `timestamptz` | `not null default now()` |
| `updated_at` | `timestamptz` | `not null default now()` |

Constraints & triggers:
- `UNIQUE (property_id, id)`
- `CREATE UNIQUE INDEX ar_invoices_number_unique ON ar_invoices(property_id, type, number) WHERE status <> 'void'`
- `CREATE UNIQUE INDEX ar_invoices_folio_unique ON ar_invoices(folio_id) WHERE type = 'invoice' AND folio_id IS NOT NULL AND status <> 'void'`
- `CHECK ((type = 'invoice' AND amount > 0 AND credit_for_invoice_id IS NULL AND due_on IS NOT NULL) OR (type = 'credit_note' AND amount < 0 AND credit_for_invoice_id IS NOT NULL AND folio_id IS NULL AND due_on IS NULL))`
- Postgres trigger `ar_invoices_immutable_guard`: blocks `DELETE` and blocks `UPDATE` of any column other than `status` and `updated_at`, and blocks transitioning out of `void`.

### Enums and allowed transitions

- `ArInvoiceType`: `invoice` ("Invoice"), `credit_note` ("Credit note").
- `ArInvoiceStatus`: `open` ("Open", `ToneWarning`), `settled` ("Settled", `ToneSuccess`), `void` ("Void", `ToneNeutral`).
  - Allowed transitions: `open -> settled`, `settled -> open`, `open -> void`, `settled -> void` (credit notes only). `void` is terminal.

## Pages and routes

| Page / Action | Route | Permission |
| --- | --- | --- |
| Invoices list | `GET /p/{code}/finance/city-ledger/invoices` | `company.view` |
| Invoice show | `GET /p/{code}/finance/city-ledger/invoices/{invoice}` | `company.view` |
| Invoice PDF | `GET /p/{code}/finance/city-ledger/invoices/{invoice}/pdf` | `company.view` |
| Issue credit note | `POST /p/{code}/finance/city-ledger/invoices/{invoice}/credit-notes` | `city-ledger.credit-note` |
| Void invoice/credit note | `POST /p/{code}/finance/city-ledger/invoices/{invoice}/void` | `city-ledger.invoice` (invoice) / `city-ledger.credit-note` (credit note) |
| Settle folio to city ledger | `POST /p/{code}/folios/{folio}/city-ledger` | `city-ledger.invoice` |
| Void invoice and reopen folio | `POST /p/{code}/folios/{folio}/void-invoice` | `city-ledger.invoice` |

Sidebar: adds **AR invoices** in **Finance** area for `company.view`.

Estatell React references: `resources/js/pages/finance/city-ledger/invoices/index.tsx`, `show.tsx`.

## Tests

| Roommah test (`tests/feature/cityledger/`) | Estatell test | Case |
| --- | --- | --- |
| `TestSettleToCityLedgerFlow` | `SettleToCityLedgerTest.php` | RM 100.00 settle, `DIRECT_BILL` line `-100.00`, key `city-ledger:{id}:1`, 30d & null terms, ThirdParty while in-house, over-limit settle allowed with warning |
| `TestSettleToCityLedgerRefusalsAndReopen`, `TestVoidInvoiceAndReopenThenSettleAgain` | `SettleToCityLedgerTest.php` | Refusals write nothing; live AR blocks reopen; void-and-reopen plus RM 20.00 charge leads to RM 120.00 re-settle with the same number and key `:2` |
| `TestIssueAndVoidCreditNotes` | `ArCreditNoteTest.php` | RM 500.00 invoice -> RM 100.00 partial credit (balance 400.00); RM 200.00 + RM 300.00 settles; invalid credit refusals; void credit note reopens invoice; invoice void blocked by live credit notes |
| `TestArInvoicePagesAndPdf` | `ArInvoicePagesTest.php`, `ArInvoicePdfTest.php` | List/show/PDF props, permissions, cross-property 404, VOID stamp, pre-settlement guest payments shown as Paid at property, `DIRECT_BILL` excluded from lines |
