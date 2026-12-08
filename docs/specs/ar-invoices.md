# AR invoices and credit notes (6c)

**Scope:** Port (from [features.md](../features.md))
**Status:** Draft

## Open questions

1. **AR invoice voiding and folio reopen (noted in `docs/features.md` line 177):** Confirm Estatell's rule for Roommah:
   - An Open AR invoice with **no active allocations** and **no non-void credit notes** can be voided (`VoidArInvoice`).
   - Voiding an AR invoice leaves the folio untouched on its own; **Void invoice and reopen** on the folio voids the AR invoice, reopens the folio, and posts an immutable reversal line for the `DIRECT_BILL` line so the balance returns to the folio and settling again reuses the folio's invoice number with a new `city-ledger:{folio_id}:{n}` key.
   - If the folio is held by an active LHDN MyInvois submission (`einvoice_folio_lock`), **Void invoice and reopen** is refused and staff must issue a credit note instead.
2. **Credit note document numbering (Decision 22):** Confirm `CN-{CODE}-00001` via `core.NextFinancialDocumentNumber` (adding a configurable `credit_note_prefix` defaulting to `CN` on `property_print_settings`, matching `INV`, `RCP`, `RFN`).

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
     - `paid_amount` and `outstanding_amount` are **never stored**; invoice balance is always computed as `amount + sum(non-void credit notes) - sum(active allocations)`.
     - `status` (`open`, `settled`, `void`) is allowed to transition only via locked ledger actions (`open <-> settled` synced from exact zero balance inside the transaction; `open -> void` terminal, never un-voided), preserving partial unique indexes `WHERE status <> 'void'`.
  2. **Closed/auditing business date guard (Decision 27):** All writes (`SettleToCityLedger`, `IssueCreditNote`, `VoidInvoiceAndReopen`) call `EnsureBusinessDateOpen`, refusing both `closed` and `auditing` business dates.
  3. **Document numbering (Decision 22):** AR invoices reuse `folios.invoice_number` (`INV-{CODE}-00001`). Credit notes draw from `core.NextFinancialDocumentNumber(ctx, prop, "credit_notes")` (`CN-{CODE}-00001`).
  4. **PDF library (Decisions 64 & 68):** AR invoice and credit note PDFs render on demand via `integrations/pdfdoc` (`github.com/signintech/gopdf`), never `dompdf`, embedding Geist fonts and property letterhead.
  5. **E-invoicing lock:** Roommah already ships MyInvois (`actions/ledger/einvoice_folio_lock.go`). `VoidInvoiceAndReopen` checks the e-invoice folio lock before voiding/reopening.
  6. **Unit terminology & group folios:** Master and ThirdParty folios in Roommah attach to `stay_groups` (`master_stay_group_id`, `third_party_stay_group_id`). In-house unit checks inspect `stays` belonging to that `stay_group_id` with `status = 'checked_in'`, naming units (`"Unit 103 is still in-house. Check out all units first."`).

## Dependencies and Roommah files touched

- **Depends on:** 6a (`city-ledger-companies.md`), existing folio/routing/close/reopen in `actions/ledger/`. Coordinates with 6d (`ar_allocations` block voiding and reduce balance), 6e (`CreditCheck` supplies the non-blocking over-limit warning on Settle), and 6h (`QueueCompanyBillingSync`).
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
     2. Posts one negative `DIRECT_BILL` payment-kind `folio_lines` row for `-balance` on the open business date, with `idempotency_key = "city-ledger:{folio_id}:{n}"` where `n = 1 + count(non-reversal DIRECT_BILL lines on folio)`. No `payments` row and no receipt number are created.
     3. Closes the folio (issuing `folios.invoice_number` if null).
     4. Creates the `ar_invoices` row (`type = 'invoice'`, `status = 'open'`, `number = folio.invoice_number`, `issued_on = business_date`, `due_on = issued_on + payment_terms_days` or `issued_on` if null, `amount = balance`), logs `ar_invoice.created` on the company, and queues company billing sync (6h).
2. **Reopen guard & late charges:**
   - `ReopenFolio` refuses any folio with a non-void AR invoice (`folio_has_ar_invoice`).
   - Late charges after settlement cannot post to the settled folio; staff create a third-party folio for the company, route/post the charge, and settle it as a separate AR invoice.
3. **Issue credit note (`city-ledger.credit-note`):**
   - Dialog on the AR invoice page (shown on every non-void invoice; explains blocking active allocations when balance is `0.00` or amount exceeds balance).
   - Creates a negative `ar_invoices` row (`type = 'credit_note'`, `credit_for_invoice_id = invoice.id`, `folio_id = null`, `due_on = null`, `amount = -credit`, `status = 'settled'`, `reason = required`, `number = CN-...`), updates the parent invoice to `settled` when its balance reaches `0.00`, logs `ar_invoice.credit_note_issued` on the company, and queues billing sync.
4. **Void AR invoice or credit note (`city-ledger.invoice` for invoice, `city-ledger.credit-note` for credit note):**
   - Invoice: allowed only when `status = 'open'`, zero non-void credit notes, and zero active allocations. Sets `status = 'void'`, freeing its number and `folio_id` partial unique indexes. Does not touch the folio.
   - Credit note: sets `status = 'void'`. If parent invoice was `settled` and its calculated balance is now `> 0.00`, returns parent to `open`.
   - Logs `ar_invoice.voided` on the company and queues billing sync.
5. **Void invoice and reopen (on settled folio):**
   - In one transaction: verifies no active MyInvois lock, voids the live AR invoice (refusing if credit notes or active allocations exist and listing them in the dialog), reopens the folio, and inserts a reversal line (`reversal_of_id`) for the `DIRECT_BILL` line so the folio balance returns to owed. Settling again creates a new AR invoice with the same `invoice_number` and key `city-ledger:{folio_id}:2`.
6. **Invoices list, detail page, and PDF (`company.view`):**
   - List (`GET .../finance/city-ledger/invoices`): newest first, search by number or company, filter by type and status. Overdue Open invoices (`business_date > due_on`) highlight due date in danger tone.
   - Detail (`GET .../finance/city-ledger/invoices/{invoice}`): header, totals (amount, credit notes, balance), read-only folio lines (excluding `DIRECT_BILL` lines and their reversals, matched by transaction code), credit notes list, allocations list (6d), Download PDF, Issue credit note, Void.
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
| `credit_for_invoice_id` | `bigint` | `nullable references ar_invoices(id)` |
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
| `TestSettleToCityLedgerRefusalsAndReopen` | `SettleToCityLedgerTest.php` | All 8 refusals write nothing; reopen blocked by live AR invoice and allowed after void; void-and-reopen + RM 20.00 charge -> RM 120.00 re-settle with same number & key `:2` |
| `TestIssueAndVoidCreditNotes` | `ArCreditNoteTest.php` | RM 500.00 invoice -> RM 100.00 partial credit (balance 400.00); RM 200.00 + RM 300.00 settles; invalid credit refusals; void credit note reopens invoice; invoice void blocked by credit note or allocation |
| `TestArInvoicePagesAndPdf` | `ArInvoicePagesTest.php`, `ArInvoicePdfTest.php` | List/show/PDF props, permissions, cross-property 404, VOID stamp, pre-settlement guest payments shown as Paid at property, `DIRECT_BILL` excluded from lines |
