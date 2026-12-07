# Tax links

**Scope:** Core fix to [features.md](../features.md) row "Taxes".
**Status:** Done

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs `docs/06-catalogues/03-taxes.md`
- Code `app/Services/Catalogues/TaxCalculator.php` (taxes that have the source code in `applicableTransactionCodes`), `app/Actions/Catalogues/UpdateRoomRevenueTaxes.php`, `CreateChargeItem.php` (`tax_ids`), `SeedTaxes.php`

## The bug

Roommah seeded `tax_transaction_codes` but never read it. Every enabled tax applied to every charge, so the RM10 flat tourism tax landed on cleaning fees, add-ons and card surcharges.

## Behaviour

- A posting is taxed by the enabled taxes linked to its transaction code, as in Estatell.

| Posting | Code |
| --- | --- |
| Nights, night price fixes, booking quotes, room statistics forecast | `unit_revenue` |
| Charge item or add-on | The item's code |
| Free-text charge (no item) | `fee_revenue` (FEE) |
| Card surcharge | The method's surcharge item, else FEE |
| Booking cancellation fee | `cancellation_revenue`, without collect-at-check-in taxes |

- Foreign-guest-only taxes still drop out for a domestic guest.
- Staff set an item's taxes on **Settings → Catalogues** (Taxes column). They set unit revenue taxes once, and those taxes apply to all five unit revenue codes: nights, no-shows, cancellations, late checkouts and early departures.
- A new property follows Estatell: SST and tourism tax link to the unit revenue codes only. Starter charge items have no taxes.

## Data

`tax_transaction_codes (tax_id, transaction_code_id)` is the only source. There is no new table. The migration `2026_12_07_000054_backfill_tax_code_links` keeps existing properties close to what they charged before:

- A tax with no links gets the unit revenue codes.
- A percent tax also gets every other charge code.
- A flat tax stays on unit revenue only. This is the fix.

## Routes

| Route | Handler |
| --- | --- |
| `PUT /p/{code}/settings/charge-items/{item}/taxes` | `chargeitemtaxes.Update` |
| `PUT /p/{code}/settings/unit-revenue-taxes` | `unitrevenuetaxes.Update` |

A tax from another property is refused on `tax_ids`. An empty list removes all taxes.

## Tests

| Roommah test | Case |
| --- | --- |
| `TestTaxesApplyOnlyToLinkedCodes` | Night 300.00 gets SST 24.00 and tourism tax 10.00. A cleaning fee gets no tax until SST is linked, then 4.00 on 50.00. Another property's tax is refused. Setting unit revenue to SST alone removes the tourism tax links |

## Open questions

- Unit revenue policies with their own taxes (Estatell `own_taxes`) are not ported. All five unit revenue codes share one list.
- Collected-tax moves and tax waivers are still open (Phase 5 row).
