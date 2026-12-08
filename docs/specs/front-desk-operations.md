# Front-desk operations

**Scope:** Core & Port from [features.md](../features.md) (section 18 Front desk → Operations).
**Status:** Done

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

### 2. Undo check-in and early check-out

- **Undo check-in (`POST /p/{code}/stays/{stay}/undo-check-in`):** reverts a `checked_in` stay to `confirmed` and clears `checked_in_at` when checked in during the current open business date (`checked_in_at >= business_dates.opened_at`), no night has been posted, and a non-empty `reason` is provided. Keeps unit assignment, registration cards, and any posted folio lines/payments. Dispatches door-lock sync to revoke passcodes.
- **Early check-out (`POST /p/{code}/stays/{stay}/early-check-out`):** shortens a `checked_in` stay's departure date to `prop.BusinessDate` (`arrival_date < business_date < departure_date`), posts any `early_departure` policy fee on unused nights (`early_departure:{stay}:{n}` + `early_departure_revenue` taxes, waivable with reason), deletes unposted unused nights (`date >= business_date`) and future unposted add-ons, optionally refunds remaining credit (`payment.refund`), requires the unit folio balance to reach `0.00` (closing the settled folio), creates a turnover cleaning task, and dispatches door-lock sync + receipt + ARI dirty. Any refusal rolls back the whole transaction so no fee or trimmed night is left on an in-house stay.

### 3. Unit assignment and auto-assign

- **Auto-assign priority:** free available units of the stay's `unit_type_id` ordered by: linked `door_locks` first (even if dirty, so guests get a PIN-enabled unit), then `clean`/`inspected` before `dirty`, then `unit_groups.position`, then `units.position`, then `units.id`.
- **On booking save:** respects `property_settings.auto_assign_units` (default on). A staff-picked unit always wins. When type availability exists across split units but no single unit is free for the whole stay (or when `auto_assign_units` is off), the stay saves unassigned (`unit_id = null`) rather than failing.
- **Last-chance on check-in:** checking in an unassigned stay attempts auto-assign when `auto_assign_units` is on.
- **Assign / Move unit (`GET/POST /p/{code}/stays/{stay}/unit-assignment` and `POST /p/{code}/stays/{stay}/auto-assign`):** locks stay and unit types in ID order. First assignment (target `from_night` has no unit yet) makes reason optional; moving an assigned stay requires a reason. Earlier nights keep their previous unit. Changing unit type requires `from_night == arrival_date` (whole stay) and keeps booked night prices. Dispatches door-lock sync (and ARI dirty on unit-type change).

### 4. Group check-out

- **Preview (`GET /p/{code}/stay-groups/{group}/check-out`):** groups stays into `ready` (checked-in, departing on or before business date, not receiving another stay's scheduled charges), `money_to_settle` (checked-out/cancelled/no-show with non-zero balance), `departing_later`, `cannot_check_out`, and `already_settled`.
- **Save (`POST /p/{code}/stay-groups/{group}/check-out`):** all-or-nothing in one transaction under `lockGroupFolios`:
  - Per-stay choices: none (0.00 balance), `collect` (`payment.record`), `refund` (`payment.refund`), `move` to open Master (`folio.transfer`, plus `payment.refund` if the moved folio holds refundable payments, refunding them so the unit folio hits `0.00`).
  - **One payment for all (`one_payment`):** moves pooled `collect` rows' charges onto the paying stay's folio (refunding any held deposits on moved folios), verifies expected total (`ErrOnePaymentAmountChanged`), and records one Settlement payment (`payment:{key}:all`).
  - Checked-in stays transition to `checked_out`, create turnover cleaning tasks, close their settled unit folios, and dispatch door-lock revoke + receipt emails. Already checked-out / cancelled / no-show stays settle and close without a second check-out event.
  - **Send to City ledger after check-out** (`city-ledger.invoice`) settles the eligible Master folio after the selected stay rows succeed, inside the same transaction. See [Group check-out City ledger settlement](group-checkout-city-ledger.md).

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
| `POST /p/{code}/stays/{stay}/undo-check-in` | `checkinundos.Store` |
| `POST /p/{code}/stays/{stay}/early-check-out` | `earlycheckouts.Store` |
| `GET /p/{code}/stays/{stay}/unit-assignment` | `unitassignments.Show` |
| `POST /p/{code}/stays/{stay}/unit-assignment` | `unitassignments.Store` |
| `POST /p/{code}/stays/{stay}/auto-assign` | `unitautoassigns.Store` |
| `GET /p/{code}/stay-groups/{group}/check-out` | `groupcheckouts.Show` |
| `POST /p/{code}/stay-groups/{group}/check-out` | `groupcheckouts.Store` |

## Tests

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `TestStaffCancelPostsPolicyFeeTaxAndRefundsCredit` | `FrontDeskCancellationTest.php` | Fixed RM75.00 fee + 8% tax (RM6.00) = RM81.00 against RM200.00 advance -> RM119.00 refunded, unit released, nights kept, key `cancel:{stay}:1` |
| `TestStaffCancelFreeWindowWaiveExpectedFeeAndAddOns` | `FrontDeskCancellationTest.php` | Free window posts nothing; `do_not_charge` requires reason; `expected_fee` mismatch refused; `remove_add_ons` removes unposted add-ons |
| `TestStaffNoShowEnforcesArrivalDateAndPostsFee` | `FrontDeskCancellationTest.php` | Before arrival refused; on arrival posts RM60.00 no-show fee (`no_show:{stay}:1`), releases unit |
| `TestUndoCheckInRevertsSameDayAndRefusesPostedNightOrNextBusinessDate` | `FrontDeskStayTest.php` | Reverts same-day check-in keeping unit and payment; refuses blank reason, posted night, and check-in before `business_dates.opened_at` |
| `TestEarlyCheckOutPostsFeeRefundsCreditTrimsNightsAndRollsBackWhenUnsettled` | `FrontDeskStayTest.php` | RM50.00 + 8% (RM4.00) fee rolls back when unsettled; with RM100.00 advance refunds RM46.00, trims unused nights & add-ons, closes folio, creates cleaning task; refuses arrival-day early checkout |
| `TestAutoAssignPrefersDoorLockThenCleanThenGroupAndUnitPosition` | `AutoAssignBookedUnitTest.php` | Door-lock unit beats clean unlocked; clean beats dirty; `auto_assign_units=false` leaves unassigned; `POST /auto-assign` assigns |
| `TestAssignMoveFromNightCrossTypeAndCheckInLastChanceAutoAssign` | `AutoAssignBookedUnitTest.php`, `FrontDeskRoomMoveTest.php` | Split availability saves unassigned; mid-stay move requires reason and preserves earlier nights; cross-type requires whole stay; check-in auto-assigns unassigned stay |
| `TestGroupCheckOutCollectRefundAndMoveToMasterInOneTransaction` | `CheckOutGroupTest.php` | 4 ready stays (0.00, collect 45.00, refund 100.00, move 80.00 to Master) check out & close in one transaction |
| `TestGroupCheckOutOnePaymentDepositMoveAndRollback` | `CheckOutGroupTest.php` | One payment 30.00 + 45.00 = 75.00; wrong expected total refuses & rolls back |
| `TestGroupCheckOutMoveWithDepositAndLateChargeOnCheckedOutStay` | `CheckOutGroupTest.php` | Move 95.00 charge refunds 50.00 deposit; checked-out stay late charge 30.00 settles without second check-out |
