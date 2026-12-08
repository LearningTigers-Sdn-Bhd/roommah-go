# Opening balances

**Scope:** Port from [features.md](../features.md).
**Status:** Done

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs `docs/17-onboarding/07-migration.md`, `docs/13-folio/06-folio-invoice.md`, `docs/12-reservations/12-past-and-migrated-stays.md#copy-line-by-line`
- Code `app/Actions/Folio/PostOpeningBalance.php`, `ChangeOpeningBalance.php`, `AddOldFolio.php`, `SaveOldFolios.php`
- Tests `tests/Feature/Folio/OpeningBalanceTest.php`, `tests/Feature/Reservations/OldFolioTest.php`

## Behaviour

- **One amount:** staff enter one amount carried over from the old system's folio, and optionally the old folio number. A positive amount posts a charge "Opening balance · old folio X"; a negative amount posts an adjustment "Opening credit". Changing the amount reverses the live opening line and posts the new one. Zero leaves no live line.
- **Copy line by line:** staff enter room nights, charge items, top-level taxes, and old-system payments (each with a service date before the go-live date and `migrated = true`). Re-submitting the page diffs against live migrated lines by stable row key: unchanged rows write nothing, changed rows reverse the old line (or refund an old-system payment to `old_system` with no money moved) and post a new version (`migrated:{folio}:{key}~{n}`), removed rows are reversed/refunded, and new rows are posted.
- **Mutual exclusion:** saving line-by-line rows reverses any live One-amount opening balance in the same transaction; setting a non-zero One-amount opening balance reverses/refunds all live migrated lines first.
- Moving or reversing a migrated line keeps `migrated = true` on both copy and reversal.

## Rules

- Open only while the business date is within `property_settings.migration_window_days` (default 60; `0` closes the window) after go-live (the property's first business date).
- The folio must be open and the business date open. Amounts have at most 2 decimals; line-by-line rows must be strictly positive, quantity 1–999 (1 for tax and payment), at most 500 rows, and every service date strictly before the go-live date.
- One-amount lines carry `source_type = 'opening_balance'`, `source_id` = folio id, keys `opening:{folio}:{n}`.
- Copy-line-by-line rows carry `migrated = true`, keys `migrated:{folio}:{key}` (and `~{n}` on edits), no auto-calculated taxes, and old-system payments carry `method = 'old_system'` with `receipt_number = null` and a required reference.
- The old folio number is stored once, in `folios.legacy_number`.
- Permission: `folio.manual`.

## Data

`folios.legacy_number`, `folio_lines.migrated` (indexed), `property_settings.migration_window_days`.

## Pages and routes

| Route | Handler |
| --- | --- |
| `PUT /p/{code}/stays/{stay}/opening-balance` | `openingbalances.Update` |
| `GET /p/{code}/stays/{stay}/old-folio` | `oldfolios.Show` |
| `PUT /p/{code}/stays/{stay}/old-folio` | `oldfolios.Update` |

## Tests

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `TestOpeningBalanceIsReplacedByReversal` | `OpeningBalanceTest.php` | Set 150.00 + OLD-7, replay idempotent, change to -20.00, clear to 0 |
| `TestOpeningBalanceClosesSixtyDaysAfterGoLive` | `OpeningBalanceTest.php` | Refused 61 days after go-live |
| `TestOldFolioLineByLineSaveReplayEditAndPaymentRefund` | `OldFolioTest.php` | 100.00 + 120.00 + 2×6.00 + 17.76 tax - 150.00 old-system payment = 99.76; replay writes nothing; edit/remove/refund -> 55.76 |
| `TestOldFolioSwitchesWithOpeningBalanceAndEnforcesGoLiveAndWindow` | `OldFolioTest.php` | Go-live date refused; switching between One amount (1080.00) and line-by-line (100.00) reverses the other; window=0 blocks GET and PUT |
