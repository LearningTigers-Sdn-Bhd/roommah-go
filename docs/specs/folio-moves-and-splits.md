# Folio moves and splits

**Scope:** Port from [features.md](../features.md).
**Status:** Done

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs `docs/13-folio/07-move-charges.md`
- Code `app/Actions/Folio/MoveCharges.php`, `TransferLines.php`, `SplitLine.php`, `CloseSettledUnitFolio.php`, `app/Services/Folio/MoveChargesPreview.php`
- Tests `tests/Feature/Folio/MoveChargesTest.php`

## What changes for short-term rentals

Moves, splits and scheduled-charge choices work between the open folios of one reservation (unit, master and third-party folios) on the reservation billing page.

## Behaviour

- **Move:** staff pick an open target folio, tick posted charges from the other open folios, and optionally choose how each unit's scheduled charges should route (`room` or `all`). Each charge is copied to the target with its live tax and discount children, then the original is reversed on its own folio. Source type, source id and service date stay, so reports still find the night or add-on.
- **Scheduled choices:**
  - `room` saves one manual rule (`stay_id` + `unit` category → target folio).
  - `all` saves two manual rules (`stay_id` + `unit` category → target, and `stay_id` + all categories → target) so the unit overrides a `billing_mode` room rule without editing it.
  - A manual rule with the same selectors and another target is replaced; one already pointing at the target is kept without logging a duplicate. `billing_mode` rules are never touched.
  - A checked-out unit's folio left at `0.00` after its charges move closes automatically.
- **Split:** staff split one charge into 2 to 20 parts, each on an open folio of the reservation. The original is reversed. Each part is a new charge, taxed again on its own amount from the charge's live tax rows. A flat tax goes on the first part only, for the charge's whole quantity.

## Rules

- At least one posted line or one scheduled choice is required.
- Only top-level charges move: not taxes, discounts, payments, refunds, reversals or reversed lines. Payments never move; move the charges to the money.
- Source and target folios must be open and belong to the reservation. A line or stay from another reservation is `404`.
- At most 200 posted charges per move.
- Each scheduled stay must hold inventory (not cancelled or no-show) and have at least one unposted night on or after the property's business date. Tonight's night does not count once the stay has checked out.
- Split parts must add up to the charge's unit amount × quantity. Each part is above 0.00 with at most 2 decimals.
- A charge with a live discount cannot be split. Remove the discount first.
- Both actions need `folio.transfer` and an open business date, and run in one transaction under the reservation lock. All checks run before the first write so any refusal rolls back posted moves and rules together.
- Idempotency: a move uses keys `transfer:{token}:{line}`. A split uses `split:{key}:{part}` with a key from the browser. Sending the same split key again does nothing.

## Data

No new tables. Moves and splits write new `folio_lines` (copies, parts and reversals), scheduled choices upsert `folio_routing_rules` (`source = 'manual'`), and one activity log entry is recorded (`folio.charges_moved`, `folio.line_split`).

## Pages and routes

| Route | Handler |
| --- | --- |
| `POST /p/{code}/stay-groups/{group}/folio-moves` | `foliomoves.Store` |
| `POST /p/{code}/stay-groups/{group}/folio-lines/{line}/splits` | `linesplits.Store` |

The reservation billing page shows a **Move charges** card (posted charges plus per-stay scheduled routing choices) and a **Split** form under each movable charge.

## Tests

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `TestMoveChargeCarriesItsTaxAndReversesTheSource` | `MoveChargesTest.php` | Room 100.00 + tax 10.00 moves to a third-party folio. Source balance 0.00, target 110.00. Moving again, an empty move and moving a tax line are refused |
| `TestMoveRefusesLinesOutsideTheGroup` | `MoveChargesTest.php` | A charge from another stay is `404` and nothing is reversed |
| `TestSplitChargeTaxesEachPart` | — | Parts that do not add up are refused. 60.00 / 40.00 gives balances 66.00 and 44.00. A replay with the same key adds nothing |
| `TestMoveScheduleRoomAndAllChoicesRouteFutureCharges` | `MoveChargesTest.php` | `room` creates one manual rule; `all` creates both rules and wins over a `billing_mode` room rule without touching it; repeat is idempotent; future room night and add-on route to the target |
| `TestMoveScheduleRejectsIdleOrForeignStayAndRollsBackLines` | `MoveChargesTest.php` | Foreign stay is `404`, checked-out stay with no remaining nights refuses and rolls back posted moves, and a checked-out unit folio left at 0.00 closes after its charges move |

## Open questions

- Collected-tax moves are tracked in [tax waivers](tax-waivers.md).
- There is no undo for regular charge moves. Staff move the charge back.
