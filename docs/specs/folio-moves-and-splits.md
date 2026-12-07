# Folio moves and splits

**Scope:** Port from [features.md](../features.md).
**Status:** Done (posted moves and splits; scheduled-charge choices are open)

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs `docs/13-folio/07-move-charges.md`
- Code `app/Actions/Folio/MoveCharges.php`, `TransferLines.php`, `SplitLine.php`
- Tests `tests/Feature/Folio/MoveChargesTest.php`

## What changes for short-term rentals

Moves and splits work between the open folios of one reservation (unit, master and third-party folios). The full two-column move page and its scheduled-charge choices are not ported yet. Staff use a card on the reservation billing page instead.

## Behaviour

- **Move:** staff pick an open target folio and tick charges from the other open folios. Each charge is copied to the target with its live tax and discount children, then the original is reversed on its own folio. Source type, source id and service date stay, so reports still find the night or add-on.
- **Split:** staff split one charge into 2 to 20 parts, each on an open folio of the reservation. The original is reversed. Each part is a new charge, taxed again on its own amount from the charge's live tax rows. A flat tax goes on the first part only, for the charge's whole quantity.

## Rules

- Only top-level charges move: not taxes, discounts, payments, refunds, reversals or reversed lines. Payments never move; move the charges to the money.
- Source and target folios must be open and belong to the reservation. A line from another reservation is `404`.
- At most 200 charges per move.
- Split parts must add up to the charge's unit amount × quantity. Each part is above 0.00 with at most 2 decimals.
- A charge with a live discount cannot be split. Remove the discount first.
- Both actions need `folio.transfer` and an open business date, and run in one transaction under the reservation lock.
- Idempotency: a move uses keys `transfer:{token}:{line}`. A split uses `split:{key}:{part}` with a key from the browser. Sending the same split key again does nothing.

## Data

No new tables. Moves and splits write new `folio_lines` (copies, parts and reversals) and an activity log entry (`folio.charges_moved`, `folio.line_split`).

## Pages and routes

| Route | Handler |
| --- | --- |
| `POST /p/{code}/stay-groups/{group}/folio-moves` | `foliomoves.Store` |
| `POST /p/{code}/stay-groups/{group}/folio-lines/{line}/splits` | `linesplits.Store` |

The reservation billing page shows a **Move charges** card and a **Split** form under each movable charge.

## Tests

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `TestMoveChargeCarriesItsTaxAndReversesTheSource` | `MoveChargesTest.php` | Room 100.00 + tax 10.00 moves to a third-party folio. Source balance 0.00, target 110.00. Moving again, an empty move and moving a tax line are refused |
| `TestMoveRefusesLinesOutsideTheGroup` | `MoveChargesTest.php` | A charge from another stay is `404` and nothing is reversed |
| `TestSplitChargeTaxesEachPart` | — | Parts that do not add up are refused. 60.00 / 40.00 gives balances 66.00 and 44.00. A replay with the same key adds nothing |

## Open questions

- Scheduled-charge choices on the move page (route future nights to the target) are not ported. Staff use routing rules for now.
- Collected-tax moves wait for the tax-link decision (see the tax waivers row).
- There is no undo. Staff move the charge back.
- A `transfer_group_id` column would let reports join a copy to its reversal. Today the activity log holds the line ids.
