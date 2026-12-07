# Folio discounts

**Scope:** Port (from [features.md](../features.md))
**Status:** Done

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs: `docs/13-folio/04-folio-discounts.md`
- Code (read for behaviour only): `app/Services/Folio/DiscountQuote.php`, `app/Actions/Folio/ApplyDiscount.php`, `RemoveDiscount.php`, `ReverseLine.php`
- Tests (the expected results): `tests/Feature/Folio/FolioDiscountTest.php`, `FolioTabDiscountTest.php`

## What changes for short-term rentals

- Discounts apply to a stay's own folio. Master and third-party group folios do not offer discounts yet.
- Roommah's roles map as: `folio.discount` for Owner, Manager, Operations and Finance; `folio.discount-open` for Owner, Manager and Finance.
- Unit-only scope matches nightly charges and charge items whose code is in the `unit` category.
- The booking-time discount on a stay (`stays.discount_id`) is stored but not posted by the night audit, the same as Estatell.

## Behaviour

1. On an open folio, staff with `folio.discount` choose a discount. The page asks the server for a quote: the eligible charges, each share and a fingerprint.
2. For an open discount, or a fixed one that allows override, staff with `folio.discount-open` enter or change the amount.
3. Apply recalculates the quote. If the fingerprint differs it refuses with "Folio charges changed. Review the discount again."
4. Each eligible charge gets one discount line under it, and each live percent tax line of that charge gets a negative tax line under the discount line.
5. "Remove discount" on a discount line reverses it and its tax lines. The charge stays.

## Rules

- Eligible: charge lines on the folio, not reversed, amount above 0.00, posted on or before the business date, not a child line, and with no live discount. Tax lines are never targets.
- Percent: each share is the charge amount times the percentage, rounded to 0.01. 10% of RM100.00 and RM50.00 gives RM10.00 and RM5.00.
- Fixed or open: split in proportion to each charge, rounded to 0.01, and the last charge in line order takes the remainder. RM100.00 across three RM100.00 charges gives RM33.33, RM33.33 and RM33.34.
- The amount is above 0.00, has at most two decimals and is at most the eligible subtotal. A fixed amount can change only when the discount allows override.
- Tax: a percent tax line shrinks by its amount times share over charge amount. RM100.00 with 8% SST (RM8.00) and RM10.00 flat tourism tax, 10% off: discount −RM10.00, SST −RM0.80, tourism tax unchanged. Balance goes from RM118.00 to RM107.20.
- Inclusive tax: RM106.00 with 6% inclusive tax posts RM100.00 + RM6.00. 50% off posts −RM50.00 and −RM3.00, leaving RM53.00.
- A share or tax reduction that rounds to 0.00 posts no line. If no line posts, apply refuses.
- Removing a discount and then reversing its charge works: reversal walks every level of children and skips children already reversed.
- A removed discount cannot be applied again to the same charge, because its key is unique. Staff pick another discount.

## Data

- `folio_lines.kind` now allows `adjustment`. A discount line has kind `adjustment`, `quantity` 1, `unit_amount` equal to its negative amount, `parent_line_id` = the charge, `source_type` = `discount` and `source_id` = the discount.
- Keys: `discount:{discount_id}:{charge_line_id}`, and `{discount key}:tax:{tax_id}` for its tax lines.
- The ledger stays immutable: removal is a reversal. Reversals now copy `charge_item_id`, so reports keep the charge code on a reversed line.
- Reports resolve a discount line's code through the discount's transaction code. Night audit revenue counts discounts under `DISCOUNT`.
- Owner statements ignore discount lines. Owner revenue stays the posted night charges, as in Estatell (decision 76).

## Pages and routes

- `Stays/Folio` shows "Apply discount" (dialog `components/pms/folio/apply-discount-dialog.tsx`) and "Remove discount" on discount rows. Rows nest to any depth.
- `POST /p/{code}/stays/{stay}/discount-quotes` returns the quote as JSON.
- `POST /p/{code}/stays/{stay}/discounts` applies.
- `POST /p/{code}/stays/{stay}/folio-lines/{line}/discount-removals` removes.

## Tests

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `TestDiscountAmountsSplitLikeTheReference` | `FolioDiscountTest.php` (percent, fixed and open) | Percent shares, open amount required, proportional split, override and subtotal refusals |
| `TestOpenDiscountRemainderGoesToLastCharge` | `FolioDiscountTest.php` (split) | RM100.00 over three charges, balance RM200.00 |
| `TestDiscountReducesPercentTaxButNotFlatTax` | `FolioDiscountTest.php` (applying posts) | −RM10.00 and −RM0.80, flat tax unchanged, RM118.00 to RM107.20 |
| `TestDiscountOnInclusiveTaxCharge` | `FolioDiscountTest.php` (inclusive) | −RM50.00 and −RM3.00, balance RM53.00 |
| `TestDiscountQuoteChangeSecondApplyAndRemoval` | `FolioDiscountTest.php` (stale fingerprint, remove, reverse) | Stale quote refused, second apply finds nothing, removal and charge reversal |
| `TestDiscountAmountsNeedOpenPermission` | `FolioTabDiscountTest.php` | Operations can apply a percent discount but cannot set an amount |

## Open questions

- Owner statements count nightly charges before discounts, the same as Estatell. Should a discount on a nightly charge lower the owner's revenue?
