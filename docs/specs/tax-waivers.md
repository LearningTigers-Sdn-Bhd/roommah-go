# Tax waivers and line tax edits

**Scope:** Port from [features.md](../features.md).
**Status:** Done (unit and group waivers, add and remove line tax). Collected-tax moves and Recalculate are open.

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs `docs/06-catalogues/03-taxes.md#tax-waivers`, `docs/13-folio/08-manual-folio.md#row-menu-on-posted-lines`
- Code `app/Actions/Folio/WaiveUnitTax.php`, `RemoveUnitTaxWaiver.php`, `WaiveGroupTax.php`, `AddLineTax.php`, `RemoveLineTax.php`, `app/Services/Catalogues/TaxWaivers.php`
- Tests `tests/Feature/Folio/WaiveUnitTaxTest.php`, `WaiveGroupTaxTest.php`

## Behaviour

- **Waive a tax for a stay:** staff choose waivable taxes, a reason and a reference. The reason is either "paid to someone else" (staff name the payer) or "guest has a receipt". Live tax lines already posted on the stay's nights are reversed on the business date. Nights not posted yet, night price fixes, and the Scheduled rows leave the tax off. Add-ons and fees keep their tax.
- **Charge again:** removing the waiver brings the tax back for nights not posted yet. Lines reversed by the waiver stay reversed. To tax a posted night again, staff use Add tax.
- **Group waiver:** waives the chosen taxes for several stays of one reservation. Each stay gets only the taxes it has not waived yet and that apply to its guest. A stay with none left is skipped.
- **Add tax:** posts enabled, non-inclusive taxes under a posted charge, worked out on its net amount. The charge stays as it is.
- **Remove tax:** reverses one tax line of a posted charge. The charge and its other taxes stay.

## Rules

- A waiver needs a confirmed, checked-in or checked-out stay, a tax with `can_be_waived`, and a tax that applies to the guest. A foreign-only tax for a domestic guest is refused.
- A tax already waived is refused, which also stops a double click. Every check runs before the first write.
- The folios holding the reversed lines must be open, and the business date must be open.
- Line tax edits refuse a reversed, reversal or child line, a charge with a live discount, a tax already on the line, and an inclusive tax.
- Add tax keys are `tax-add:{form key}:{tax id}`. Sending the same form key again writes nothing.
- Permissions: `folio.waive-tax` (owner, manager, operations, finance) for waivers. `folio.manual` for line tax edits.

## Data

`stay_tax_waivers (property_id, stay_id, tax_id, reason, paid_to, reference, user_id)`, unique per stay and tax. A check makes `paid_to` required exactly when the reason is `paid_elsewhere`. Waivers are settings for future nights: removing one deletes the row. The ledger keeps its reversals.

## Pages and routes

| Route | Handler |
| --- | --- |
| `POST /p/{code}/stays/{stay}/tax-waivers` | `staytaxwaivers.Store` |
| `DELETE /p/{code}/stays/{stay}/tax-waivers/{tax}` | `staytaxwaivers.Destroy` |
| `POST /p/{code}/stay-groups/{group}/tax-waivers` | `grouptaxwaivers.Store` |
| `POST /p/{code}/stays/{stay}/folio-lines/{line}/taxes` | `linetaxes.Store` |
| `DELETE /p/{code}/stays/{stay}/folio-lines/{line}/taxes/{tax}` | `linetaxes.Destroy` |

The stay folio shows a **Taxes paid elsewhere** card, plus **Add tax** and **Remove tax** in the row actions.

## Tests

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `TestStayTaxWaiverReversesPostedNightTaxAndSkipsFutureNights` | `WaiveUnitTaxTest.php` | RM300 night with 8% tax: the waiver reverses 24.00. A missing payer and a second waiver are refused. Removing the waiver brings the tax back for future nights, and the reversal stays |
| `TestTaxThatCannotBeWaivedIsRefused` | `WaiveUnitTaxTest.php` | A tax without `can_be_waived` is refused and nothing is saved |
| `TestGroupTaxWaiverCoversEveryChosenStay` | `WaiveGroupTaxTest.php` | Two stays get a waiver each. A repeat is refused |
| `TestLineTaxRemoveAndAddBack` | — | Remove 8.00 tax, add it back with a form key, replay writes nothing, a second add is refused. Balance 108.00 |

## Open questions

- Collected-tax moves (`MoveCollectedTaxes`, `UndoCollectedTaxMove`) are not ported. Roommah does not route check-in taxes to a separate payer folio yet.
- Recalculate line tax is not ported. Staff remove and add taxes instead.
- The group waiver has a route but no form on the reservation billing page yet.
