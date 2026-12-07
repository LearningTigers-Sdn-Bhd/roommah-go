# Opening balances

**Scope:** Port from [features.md](../features.md).
**Status:** Done for "One amount". "Copy line by line" old folios are open: they need stays migrated from the old system, which is onboarding work, not Phase 5.

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs `docs/17-onboarding/07-migration.md`, `docs/13-folio/06-folio-invoice.md`
- Code `app/Actions/Folio/PostOpeningBalance.php`, `ChangeOpeningBalance.php` (line by line: `AddOldFolio.php`, `SaveOldFolios.php`)
- Tests `tests/Feature/Folio/OpeningBalanceTest.php`

## Behaviour

- Staff enter one amount carried over from the old system's folio, and optionally the old folio number.
- A positive amount posts a charge "Opening balance · old folio X". A negative amount posts an adjustment "Opening credit": money the guest already paid.
- Changing the amount reverses the live opening line and posts the new one. Zero leaves no live line.
- Saving the same amount and number again writes nothing, which also stops a double click.
- The line has no tax. Its service date is the go-live date; its posting date is the business date.

## Rules

- Open only while the business date is at most 60 days after go-live. Go-live is the property's first business date; with none yet, the window is open.
- The folio must be open and the business date open. Amounts have at most 2 decimals.
- Lines carry `source_type = 'opening_balance'` and `source_id` = the folio id. Keys are `opening:{folio}:{n}`.
- The old folio number is stored once, in `folios.legacy_number`.
- Permission: `folio.manual`.

## Tests

`tests/feature/ledger/opening_balances_test.go`
