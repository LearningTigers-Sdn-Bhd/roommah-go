# Transaction code rename

**Scope:** Port from [features.md](../features.md).
**Status:** Done

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs `docs/06-catalogues/08-code-rename.md` and `docs/06-catalogues/01-transaction-codes.md`
- Code `app/Actions/Catalogues/RecordTransactionCodeVersion.php` and the update actions for charge items, discounts, payment methods and taxes
- Tests `tests/Feature/Catalogues/TransactionCodeVersionTest.php`, `ChargeItemTest.php`, `PaymentMethodTest.php` and `DiscountTest.php`

## What changes for short-term rentals

Use Roommah's charge item, discount, payment method and tax settings. The facility and fare editors belong to their later modules. Unit revenue codes remain internal system codes without a dedicated Settings editor. The tax editor changes the posting code without editing the short tax code that Roommah uses for statutory classification.

## Behaviour

Staff with `settings.manage` may change the code of a catalogue item, including starter items. Preserve the ID, system key and category. The editor shows the current code, a note that past reports will use it, and effective history newest first. Keep issued documents and postings intact.

Resolve nightly folio lines through the property's `unit_revenue` system key. Roommah previously used the literal `ROOM` in folio-ledger reporting, so the `UNIT` filter missed posted nights. Read and filter by the current catalogue code, including after a rename. Apply the same filter to exports.

## Rules

- Codes contain uppercase ASCII letters, digits or underscores, up to 20 characters, and are unique among all transaction codes in the property.
- A change to the name or code records a version in the same transaction. Updating other fields leaves code history alone.
- Use the trading business date after go-live and the property-local date during setup. Retain one version for each effective date and keep the final edit that day. When the original predates the first edit by at least a day, record its code and name without attributing it to the first editor.
- Legacy Roommah history captured the previous code at the time of a change, without an effective date. Keep these rows and identify them by their recorded timestamp. New versions carry effective dates.

## Data

Add nullable `effective_from` and uniqueness by `(transaction_code_id, effective_from)` to `transaction_code_versions`. Existing versions retain their recorded timestamps. Scope history through the owning transaction code's `property_id`.

## Pages and routes

Use `/p/{code}/settings/catalogues` and `/p/{code}/settings/discounts`. `PUT /p/{code}/settings/catalogues/{catalogue}/{item}/code` edits the posting code through the owning charge item, tax or payment method. The existing catalogue update routes continue to record history for name and code changes. The existing tax route still toggles activation.

## Tests

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `TestFolioLedgerUsesCurrentUnitRevenueCode` | `ChargeItemTest.php` old lines follow the current code, adapted to nightly postings | `UNIT` matches an existing night, then the renamed code matches the same charge and the previous code no longer matches |
| `TestTransactionCodeHistoryTracksEffectiveDates` | `TransactionCodeVersionTest.php` | First change, same-day replacement, no-op save, and history displayed newest first |
| `TestTaxRenameKeepsPostingCodeIdentity` | `TransactionCodeVersionTest.php` | Renaming a tax updates its posting code and records its version |

## Open questions

None.
