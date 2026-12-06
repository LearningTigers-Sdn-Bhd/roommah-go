# Platform commissions, e-invoices, and daily journals

**Scope:** Port ([features](../features.md), sections 26, 30 and 31)

**Status:** Done. Live MyInvois and Bukku sandbox verification pending.

## Reference

Paths are relative to `../estatell/estatell/`.

- Commissions: `docs/30-commission-fees/01-overview.md` through `06-property-payouts.md`, `app/Actions/Commissions/`, and `tests/Feature/Commissions/`.
- E-invoices: `docs/31-einvoice/01-lhdn-myinvois.md`, `app/Actions/EInvoice/`, `app/Actions/Guests/SetGuestTaxDetails.php`, and `tests/Feature/EInvoice/`.
- Accounting: `docs/26-accounting/01-daily-journal.md`, the daily-journal and settings actions under `app/Actions/Accounting/`, and `tests/Feature/Accounting/`.

## What changes for short-term rentals

- A direct booking can span several stays and folios on one booking hold. Commission and the Curlec capture belong to that booking. Evaluate it after all linked stays end. A Channex booking is identified by its property-scoped booking revision.
- Build the MyInvois v1.1 signer with the Go standard library and verify it against the LHDN sandbox before production use.
- The accounting gateway is Bukku. Company billing sync belongs to city ledger.
- Domain code goes under `actions/commissions`, `actions/einvoice` and `actions/accounting`, with imports under the Go module path `app/actions/`. Shared ledger reads belong in `actions/ledger`.

## Behaviour

1. Platform admins maintain dated rates and property charging periods. The hourly run records ended bookings and applies ledger corrections. Admins review a commission dashboard and export, generate monthly vouchers, add reasoned adjustments to drafts, approve vouchers and record bank transfers. Property Owners with `payouts.view` can see booking entries, the next payout and past vouchers for their property and download a PDF with masked bank details.
2. A platform admin enables `EInvoicing` per property. Managers and Finance staff with `einvoice.view` can read statuses. Staff with `einvoice.manage` configure credentials and supplier details, save guest tax details, submit a closed folio, refresh a document, cancel, issue notes, run a monthly consolidation or email a validated document with its MyInvois verification link. A property can opt into submission when a folio closes for a guest who has their own tax number.
3. A platform admin enables `AccountingIntegration` per property. Owners and Managers with `accounting.manage` map transaction codes, configure Bukku and test the connection. Night audit queues a journal after closing the business date. The History page shows the result and allows staff to queue a retry.
4. Both integration flags default to off. When a flag is on but required credentials are missing, the settings page explains what is missing, affected buttons are disabled, and workers skip the call. Record one startup warning per deployment-level configuration problem. Encrypt credentials and signing material with `crypt`. Display only whether a credential is saved. Keep credentials, buyer ID numbers and raw replies out of application and activity logs.

## Rules

### Commissions and vouchers

- Booking engine is 10% of qualifying pre-tax room revenue, capped at the booked room amount before tax. Channel manager is 3% of qualifying pre-tax room revenue. Use the rate in force on booking date. A property period covers the latest unit departure date, including its end date. A later change in feature flags or periods leaves previously covered bookings eligible for correction.
- Include room, cancellation, no-show and early-departure revenue with associated discounts and reversals. Exclude SST, tourism tax and unrelated extras. RM200 plus RM16 SST produces RM20 commission at 10%. Adding a RM120 desk night leaves a RM20 commission when the booked cap is RM200. RM100 room revenue less RM10 discount plus RM50 early-departure revenue produces RM14.
- Record settled booking-engine money even without a charging period. Use the property's current business date when first recorded or corrected. A late capture fully refunded because no unit could be allocated produces no entries.
- On a RM200 capture and a RM92 refund after retaining RM100 plus RM8 SST, record +RM200 collected, −RM92 refunded, −RM0.50 refund cost and −RM10 commission. On a free cancellation, the RM200 full refund carries RM0.50 plus the RM4.72 processor fee when present, totalling RM5.22. If the processor fee is unavailable, charge RM0.50. For a RM400 two-unit booking with one RM200 unit cancelled for free, the stayed unit carries RM20 commission.
- A change from RM100 to RM60 in posted cancellation revenue produces −RM10, +RM10 reversal and −RM6 replacement. Replaying the scan writes nothing further. A RM50 cash refund against RM200 of unchanged room revenue leaves the RM20 commission. The next run appends −RM50 refunded and −RM0.50 refund fee once per gateway refund ID. A later correction to posted revenue reverses the old commission with `reversal:{id}` and posts any replacement. If the original is in a paid voucher, the correction enters the next voucher.
- On the 16th at 06:00 Malaysia time, voucher all unattached entries due through the 15th. The following month's 1st is the payout date, moved to Monday on a weekend. A later entry goes in the next cycle. Use `PV-{YYYYMM}-{property code}`.
- Carry a balance between −RM50 and zero, exclusive, through at most two consecutive cycles. The third voucher or an amount owed of at least RM50 goes to Draft. Write balanced carry-out and carry-in entries. Approval freezes the bank account and totals. A positive payout requires an active property bank account. Paid vouchers are immutable.

### MyInvois

- Build exact UBL JSON amounts from the ledger's eligible unreversed charges, adjustments and taxes. Exclude payments. Use UTC issue timestamps and ISO alpha-3 countries. Individual domestic guests require matched TIN and NRIC. Foreign guests use passport and the designated foreign TIN. The general public TIN is reserved for consolidated documents.
- Use `022` for the stay and `004` for consolidation. For RM350 at 8% SST plus RM10 tourism tax and RM50 exempt, the summary shows RM400 before tax and RM438 payable. Preserve SST rates on line subtotals. Tax types are `02` SST, `03` tourism tax, `06` other levies and `E` exempt.
- A validated invoice can be cancelled with a reason within 72 hours of validation if no active note refers to it. A credit or refund note reuses the original buyer and references the original UUID and invoice number. Active notes reserve the remaining credit. On RM350 room + RM28 SST + RM10 tourism tax, a RM108 part credit takes RM100 and RM8 SST. The property can then credit at most RM270 or take all RM280. With another RM50 exempt in the original, a RM10 part credit splits into RM8.18 taxable, RM0.65 SST and RM1.17 exempt. Apply exact rounding so a full credit of the remainder reconciles to the original.
- On the first of each month at 04:00 Malaysia time, prepare the preceding property-local month for configured properties. Target filing within seven calendar days. Use batches of at most 100 eligible stays. Exclude amounts above RM10,000, individually reported folios, and folios in an active batch. Mix neither individually issued and consolidated sales nor a property’s documents with another property's. Rejected batches release their folios for a later attempt. Prepare batches under a single property lock.
- Preparing, submitted and valid documents lock their folios against reopening and undoing checkout. A cancelled or rejected document releases the lock. Freeze the buyer snapshot and provider document before the first send attempt. Persist the attempt before calling LHDN. Reconcile an ambiguous response against MyInvois using the same document identity. Retry confirmed transient failures with backoff. Email only a validated document using the provider's public verification URL.

### Bukku

- Group immutable ledger postings for the closed date by transaction code. Credit net positive groups and debit net negative groups. The guest ledger balances the difference. Exclude opening balances, migrated lines and net-zero groups. The reference case credits RM100 accommodation and RM6 tax, debits RM50 payment and RM56 guest ledger, for RM106 per side.
- Skip an empty date. A nonzero code without a GL mapping or an account missing in Bukku fails the date before sending. Test connection resolves the saved mappings against Bukku's accounts list.
- Send one draft per property and closed business date using its currency, exchange rate 1, a stable journal reference and null unused debit or credit sides. Persist pending, pushed, failed and skipped states, attempts and the Bukku ID. On an ambiguous create response, retry the reference lookup against the same company and environment. Keep the sync available for another lookup when Bukku has yet to confirm it. Give a definitively rejected date a queued retry with backoff. Subsequent ledger corrections go to the business date on which they are posted.

## Data

| Resource | Fields and invariants |
| --- | --- |
| Commission rates | Service, effective date, rate, author. Unique service and effective date. |
| Property commission periods | Property, service, inclusive dates, author and cancellation marker. Prevent overlapping periods and preserve history. |
| Commission entries | Property, booking, service, type, signed amount, basis, rate, due date, source links, reversal link and idempotency key. Unique key per property and one reversal per original. Use database protections against edits and deletes. |
| Payout vouchers | Property, cycle, due date, typed status, transfer fields and approval snapshot. Unique cycle per property. Attach each entry once. |
| Guest tax details | Property-scoped guest TIN and statutory identity through existing guest document storage. |
| E-invoice settings | One property row for supplier information, filing options, environment, encrypted client credentials and encrypted signing material. |
| E-invoice submissions | Property, folio or month, type, typed status, original document, exact totals, frozen payload and provider identifiers. Unique operation key per property. Relational batch membership guards against double filing. |
| Accounting connections | One property row with encrypted Bukku credentials, environment, guest ledger account, switch and connection-test outcome. Reuse `transaction_codes.gl_account_code` for mappings. |
| Accounting syncs | Property, business date, operation key, typed state, attempts and external ID. Unique property and business date, and unique property and operation key. |

Use decimal money throughout. Record submit, cancel, push and settings changes in the activity log with safe metadata. Backfill permissions for existing roles. Start migrations at `2026_12_05_000029` and decisions at 60.

## Pages and routes

| Surface | Path and actions |
| --- | --- |
| Admin commissions | `/admin/commissions` and its CSV export. |
| Admin rates | `/admin/settings/commissions` to read and add rate changes. |
| Admin periods | `/admin/properties/{code}/commissions` with child resources for starting, stopping and cancelling periods. |
| Admin vouchers | `/admin/commissions/vouchers` list, detail and print view with child resources for adjustments, approvals and transfers. |
| Staff payouts | `/p/{code}/finance/payouts` and its export and voucher list, detail and print routes. |
| Guest and folio | `/p/{code}/guests/{guest}/tax-details` and `/p/{code}/stays/{stay}/folio/e-invoices` to save guest tax details and queue a folio submission. |
| E-invoice register | `/p/{code}/finance/e-invoices` and document detail. Separate resources handle cancellation, notes, refresh, email and monthly batches. |
| E-invoice settings | `/p/{code}/settings/e-invoicing` for general, connection and supplier details. |
| Accounting settings | `/p/{code}/settings/accounting` for connection, accounts and history, with resources for connection tests and sync retries. |

Protect admin writes with the existing platform admin and two-factor guards. Staff routes use the property code, feature and permission guards, and return 404 for another property's IDs.

## Tests

| Roommah tests | Reference tests | Cases |
| --- | --- | --- |
| `tests/feature/commissions` booking and ledger | `RecordDueCommissionsTest`, `ChannelManagerCommissionTest`, `CommissionLedgerTest` | Exact capture, cap, tax exclusion, fees, discounts, refunds, reversal amounts and idempotency. |
| `tests/feature/commissions` configuration | `CommissionPeriodsTest`, `CommissionRatesTest` | Seeded rates, effective dates, inclusive coverage, start/stop/cancel, activity and tenant boundaries. |
| `tests/feature/commissions` vouchers and pages | `GenerateDraftVouchersTest`, `PayoutVoucherPagesTest`, `PropertyPayoutsTest`, `CommissionDashboardTest` | Cutoff, weekend date, RM50 and third-cycle thresholds, immutability, approval, transfer, access and filtered export. |
| `tests/feature/einvoice` issuance and operations | `EInvoiceSubmissionTest`, `EInvoiceSendSafetyTest`, `EInvoiceRejectedNotificationTest` | Feature and tenant guards, buyer details, held folio, submit, retry and reconciliation, 72-hour cancel, notes, refresh, validated email and rejection. |
| `tests/feature/einvoice` consolidation and tax | `MonthlyConsolidationTest`, `EInvoiceSstTest` | Closed sales, 100-stay batches, RM10,000 ceiling, double-filing prevention, rejected batch recovery and exact tax amounts. |
| `tests/feature/einvoice` settings and signatures | `EInvoiceSettingsTest`, `EInvoicePageQueriesTest` | Credential encryption and masking, settings validation and permissions, plus local signature and digest verification against the MyInvois signing contract. |
| `tests/feature/accounting` journal and gateway | `DailyJournalTest`, `BukkuGatewayTest` | RM106 balance, correct scope, skipped date, missing mapping, auth headers, staged draft, night audit queue, retry and duplicate prevention. |
| `tests/feature/accounting` settings | `AccountingSettingsTest` | Encrypted token, scoped mappings, connection test, permission and feature guards, 404 for another property's sync. |

Use `httpclienttest` for every provider request. Reserve live signing, validation, cancellation, verification links and Bukku reference reconciliation for their respective sandboxes.

## Open questions

None. Decision 60 records the settled refund rule.
