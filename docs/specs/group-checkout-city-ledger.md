# Send to City ledger after group check-out

**Scope:** Port (from [features.md](../features.md))

**Status:** Done

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs: `docs/18-front-desk/05-group-check-out.md` (The Master folio and CheckOutGroup), `docs/15-city-ledger/02-ar-invoices.md` (Flow and Rules)
- Code: `app/Actions/FrontDesk/CheckOutGroup.php`, `app/Actions/CityLedger/SettleToCityLedger.php`
- Tests: `tests/Feature/FrontDesk/CheckOutGroupTest.php`, `tests/Feature/CityLedger/SettleToCityLedgerTest.php`

## What changes for short-term rentals

Roommah uses stays and stay groups, and keeps the existing group check-out page and its `reservations.manage` permission.

## Behaviour

1. Staff with `city-ledger.invoice` can select **Send to City ledger after check-out** for an Open Master folio billed to an Active company with direct billing enabled. The option starts unchecked. The page names the company and shows the estimated invoice amount from the current Master balance and selected moves.
2. The page shows the same informational warning as the folio action when the payer's current credit exposure exceeds its limit. Staff can proceed without an override reason.
3. The server processes the selected moves, collections, refunds and check-outs, then settles the Master folio using the shared [AR invoice rules](ar-invoices.md#behaviour) in the same transaction. A failure in any row or in Master settlement rolls back the entire save.
4. The server checks for units still in-house and unposted scheduled charges still routed to the Master, and gives staff the applicable refusal. A successful save shows the issued invoice number in the group check-out confirmation.

## Decisions made

- The checkbox applies to the Master folio only. Staff settle individual Third-party folios from the Group folios page.
- The credit warning uses current exposure when the page loads. The displayed invoice estimate includes selected moves. The server calculates the actual invoice amount from the locked Master folio after the selected changes.
- Staff can leave the checkbox clear for a partial check-out. If they request settlement with a unit still in-house, the save fails and names that unit.
- Repeat submissions follow the existing check-out and folio guards. A repeat after success cannot post another invoice or settlement line.

## Rules

- The Master must have a positive balance after the selected rows finish, and the property must have an open business date. Company status, direct billing, and remaining scheduled charges are checked on save.
- An RM 80.00 Master balance produces one RM 80.00 AR invoice and one RM −80.00 City ledger line. The invoice uses the folio number and the business date. With 30-day terms, it is due 30 days after issue.
- Collecting RM 45.00, refunding an RM 100.00 deposit and moving RM 80.00 of unit charges can happen in the same save. An initially empty Master then issues an RM 80.00 invoice.
- An RM 500.00 limit, RM 500.00 open AR and an RM 100.00 Master balance show an RM 100.00 over-limit warning. The RM 100.00 invoice still posts.

## Data

Uses the existing property-scoped `folios`, `folio_lines`, `companies` and `ar_invoices` with the same `lockGroupFolios` locks and decimal balances. The immutable settlement line uses `source_type = 'city_ledger'`, the invoice ID as its source, and `city-ledger:{folio_id}:{n}` as its idempotency key. Settlement creates no guest payment or receipt.

## Pages and routes

`resources/js/pages/Stays/Groups/CheckOut.tsx` uses the existing GET and POST `/p/{code}/stay-groups/{group}/check-out`. The GET returns eligible Master settlement details to staff with `city-ledger.invoice`. The POST accepts the optional boolean `settle_master`. A group or submitted stay outside the property returns 404.

## Tests

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `TestGroupCheckOutSettlesMasterToCityLedger` | `CheckOutGroupTest.php` settle after every room is out | RM 80.00 invoice, correct dates, closed Master, duplicate submit |
| `TestGroupCheckOutRejectsIneligibleCityLedgerCompany` | `SettleToCityLedgerTest.php` refuses ineligible folio | Suspended company or direct billing off |
| `TestGroupCheckOutCityLedgerWarnsOverCreditLimit` | `SettleToCityLedgerTest.php` warns when over limit | RM 100.00 warning and successful invoice |
| `TestGroupCheckOutCityLedgerWithCollectRefundAndMove` | `CheckOutGroupTest.php` collect, refund and add to Master | RM 45.00 collect, RM 100.00 refund and RM 80.00 invoice |
| `TestGroupCheckOutCityLedgerPermissionsAndPropertyScope` | `CheckOutGroupTest.php` permissions and cross-property route | Missing permission and 404 |
| `TestGroupCheckOutCityLedgerRollsBack` | `CheckOutGroupTest.php` one row fails, room still in-house, scheduled charges | No payment, invoice, or check-out is saved |
| `TestGroupCheckOutCityLedgerRequiresPositiveMasterBalance` | `SettleToCityLedgerTest.php` refuses when there is nothing to settle | Zero Master balance rolls back the check-out |

## Open questions

None.
