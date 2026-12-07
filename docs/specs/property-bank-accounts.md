# Property bank accounts

**Scope:** Port from [features.md](../features.md).
**Status:** Done

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs `docs/06-catalogues/07-bank-accounts.md`, `docs/02-property/05-printing-settings.md` and `docs/12-reservations/08-booking-summary.md`
- Code `app/Actions/Catalogues/{CreateBankAccount,UpdateBankAccount,ReorderBankAccounts,DeleteBankAccount}.php`
- Tests `tests/Feature/Catalogues/BankAccountTest.php` and `tests/Feature/Reservations/BookingSummaryTest.php`

## What changes for short-term rentals

Use the existing Roommah stay summary and printing settings. The company portal and AR invoice use this catalogue when those Phase 6 features arrive. Phase 5 payment proofs link to the selected account when the proof workflow is built.

## Behaviour

Staff with `settings.manage` can add, edit, turn off, turn on and reorder accounts. Unused accounts can be archived to free their number. Once a proof points at an account, staff can turn it off and the proof retains its reference. Roommah's rule for referenced settings is stricter than Estatell, which also allows archiving accounts named on reviewed proofs.

The currently available accounts appear in position order on the booking summary, followed by the property's payment notes. Staff edit the free-text notes in Printing settings. A new property has no receiving accounts by default.

## Rules

- Trim text fields and preserve spaces within the account number. The reference saves `5123 4567 8901` with its internal spaces.
- The number is unique among unarchived accounts in the same property. When supplied, SWIFT is uppercase, has no spaces and is 8 or 11 letters or digits. The reference normalizes `mbbe mykl` to `MBBEMYKL`.
- Available accounts appear first. Reactivation adds an account to the end of that list. Reordering validates the complete current available list.
- Phase 5 proofs resolve only available accounts in the same property. One available account is selected automatically. With two or more, staff or the uploader may select one. With none, the proof keeps no account reference.

## Data

`property_bank_accounts` holds the property, bank name, account holder, account number, SWIFT, activation, position, and timestamps. `property_print_settings.payment_notes` holds optional non-bank instructions. All reads and writes scope by property. Audit events omit account numbers.

## Pages and routes

`GET` and `POST /p/{code}/settings/bank-accounts` list and add records. `PUT /p/{code}/settings/bank-accounts/{account}` updates an account. `DELETE` on the same account URL archives it. `PUT /p/{code}/settings/bank-account-order` reorders them. The main catalogue links to the new page. The form follows `resources/js/components/pms/settings/bank-account-form.tsx` in the reference.

## Tests

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `TestPropertyBankAccountLifecycle` | `BankAccountTest.php` | Normalization, available order, reactivation, no-op update, and archive releases number |
| `TestPropertyBankAccountScopeAndValidation` | `BankAccountTest.php` | Property-scoped uniqueness, permissions, invalid SWIFT, cross-property lookup and stale order |
| `TestStaySummaryShowsAvailableBankAccounts` | `BookingSummaryTest.php` | Summary includes the property's available accounts and payment notes |

## Open questions

None.
