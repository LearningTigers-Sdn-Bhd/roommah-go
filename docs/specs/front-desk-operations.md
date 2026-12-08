# Front-desk operations

**Scope:** Core & Port from [features.md](../features.md) (section 18 Front desk → Operations).
**Status:** Building

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs: `docs/18-front-desk/01-check-in-and-check-out.md`, `02-room-and-bed-assignment.md`, `05-group-check-out.md`
- Code: `app/Actions/FrontDesk/CancelUnit.php`, `CancelUnitAndRefund.php`, `MarkNoShow.php`, `PostUnitPolicyFee.php`, `UndoCheckIn.php`, `EarlyCheckOut.php`, `AutoAssignBookedUnit.php`, `AutoAssignRooms.php`, `CheckOutGroup.php`
- Tests: `tests/Feature/FrontDesk/FrontDeskCancellationTest.php`, `FrontDeskStayTest.php`, `AutoAssignBookedUnitTest.php`, `CheckOutGroupTest.php`

## What changes for short-term rentals

- Units only (no dorm beds).
- Plain status transitions (`handlers/stays/staystatuses`) and drag-to-move/extend (`handlers/stays/staytimelines`) already exist and are reused, not duplicated.
- Policy fee calculation reuses `actions/ledger/policy_fees.go` shared with direct booking cancellations (`actions/booking/policy.go`).

## Behaviour

### 1. Staff cancel and no-show with refund and policy fee

- **Cancel (`POST /p/{code}/stays/{stay}/cancel`):** cancels a `confirmed` stay, posts any cancellation policy fee (from the stay's saved booking hold policy, else active `booking_cancellation_policies`, else `unit_revenue_policies` `cancellation`) with its non-collect-at-check-in `cancellation_revenue` taxes, releases unit assignment while keeping `stay_nights` as history, optionally removes unposted `stay_add_ons`, and optionally refunds remaining folio credit (requires `payment.refund`) in the same transaction.
- **No-show (`POST /p/{code}/stays/{stay}/no-show`):** marks a `confirmed` stay on or after its arrival date (`business_date >= arrival_date`) as `no_show`, posts any `no_show` unit revenue policy fee with `no_show_revenue` taxes, optionally removes unposted add-ons, and releases unit assignments.
- **Waive fee (`do_not_charge`):** skips posting the fee and requires a non-empty `reason`.
- **Optimistic fee check (`expected_fee`):** refuses with `ErrPolicyFeeChanged` if the calculated pre-tax fee differs from what staff saw.

## Rules

- Refunds and fees are immutable ledger lines, never edits.
- Fee idempotency keys are `cancel:{stay}:{n}` and `no_show:{stay}:{n}` so reinstating and cancelling again charges again.
- No-show is refused before the stay's arrival date (`business_date < arrival_date`).
- Permissions: `reservations.manage` (and `payment.refund` for refunding credit on cancel).

## Data

No new tables. Reuses `stays`, `stay_nights`, `stay_add_ons`, `folios`, `folio_lines`, `payments`, `unit_revenue_policies`, `booking_cancellation_policies`, `booking_cancellation_steps`.

## Pages and routes

| Route | Handler |
| --- | --- |
| `POST /p/{code}/stays/{stay}/cancel` | `staycancellations.Store` |
| `POST /p/{code}/stays/{stay}/no-show` | `staynoshows.Store` |

## Tests

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `TestStaffCancelPostsPolicyFeeTaxAndRefundsCredit` | `FrontDeskCancellationTest.php` | Fixed RM75.00 fee + 8% tax (RM6.00) = RM81.00 against RM200.00 advance -> RM119.00 refunded, unit released, nights kept, key `cancel:{stay}:1` |
| `TestStaffCancelFreeWindowWaiveExpectedFeeAndAddOns` | `FrontDeskCancellationTest.php` | Free window posts nothing; `do_not_charge` requires reason; `expected_fee` mismatch refused; `remove_add_ons` removes unposted add-ons |
| `TestStaffNoShowEnforcesArrivalDateAndPostsFee` | `FrontDeskCancellationTest.php` | Before arrival refused; on arrival posts RM60.00 no-show fee (`no_show:{stay}:1`), releases unit |
