# Discount catalogue

**Scope:** Port from [features.md](../features.md).
**Status:** Done

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs `docs/06-catalogues/05-discounts.md` and `docs/06-catalogues/08-code-rename.md`
- Code `app/Actions/Catalogues/{CreateDiscount,UpdateDiscount,ReorderDiscounts,SeedDiscounts}.php` and `database/migrations/2026_09_29_233241_create_discounts_table.php`
- Tests `tests/Feature/Catalogues/DiscountTest.php`

## What changes for short-term rentals

Room-only discounts target Roommah's five unit revenue codes. Roommah keeps each discount's name on its transaction code so there is one name to update.

## Behaviour

Staff with `settings.manage` can list, create, edit, deactivate, reactivate and reorder property discounts. Each discount owns its transaction code. The discount and code are saved together. A rename preserves the code ID and any system key. Reactivation appends to the active list. Reordering requires every current active discount exactly once. Staff can choose inactive charge codes as targets.

Malaysian properties receive one Open, All charges discount on the `discount` system code. A forward migration backfills the catalogue for existing Malaysian properties with that system code. Reseeding preserves staff changes.

Booking-form and folio application use this catalogue in their respective Phase 5 slices.

## Rules

- Percentage values range from 1 to 100 and staff cannot override them. The reference creates a 10% staff rate, updates it to 15%, and rejects 0.5% and 100.01%.
- Fixed amounts are positive property-currency values with up to two decimal places. The reference uses MYR 50.00 with override allowed and rejects 0 and 1.001.
- Open values are `NULL` and staff enter the amount when they apply the discount. The reference discards a submitted value of 25.
- The Estatell migration's percentage and fixed branches evaluate to unknown when the value is `NULL`. PostgreSQL accepts unknown in a `CHECK`. Roommah follows the documented rule by requiring `value IS NOT NULL` explicitly in both branches.
- Names are unique within the discount catalogue ignoring case, including inactive entries. Codes use uppercase letters, digits and underscores, up to 20 characters, and are unique across the property's transaction codes.
- Selected scope requires one or more charge codes from the same property. All charges applies to charge codes. Unit only targets unit revenue codes. Changing away from Selected clears its targets.

## Data

`discounts` holds `property_id`, the owned `transaction_code_id`, typed pricing and scope, decimal value, override flag, position and active state. `discount_transaction_codes` links Selected discounts to their targets. Discount configuration never edits ledger lines.

## Pages and routes

`GET /p/{code}/settings/discounts` renders `Settings/Discounts`. `POST` on the same path creates a discount. `PUT /p/{code}/settings/discounts/{discount}` saves changes, and `PUT /p/{code}/settings/discount-order` saves the active order. Link to the page from the existing catalogue. The form follows `resources/js/pages/settings/discounts/index.tsx` in the reference.

## Tests

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `TestDiscountCatalogueLifecycle` | `DiscountTest.php` | Starter, 10% creation, 15% update, code change, disable, reactivation and ordering |
| `TestDiscountPricingAndScope` | `DiscountTest.php` | Open value 25 discarded, fixed MYR 50.00, invalid bounds, scoped targets |
| `TestDiscountDatabaseRejectsMissingValues` | `DiscountTest.php` database invariants, extended | Percentage and fixed rows with `NULL` fail at the database |
| `TestDiscountCatalogueAccess` | `DiscountTest.php` | Settings permission and cross-property 404 |

## Open questions

None.
