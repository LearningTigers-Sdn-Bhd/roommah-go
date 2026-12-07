# Group bookings

**Scope:** Port from [features.md](../features.md).
**Status:** Done

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs `docs/12-reservations/02-group-bookings.md` and `docs/13-folio/03-routing.md`
- Code `app/Actions/Reservations/CreateReservation.php`, `AddUnit.php` and `UpdateReservationGroup.php`
- Tests `tests/Feature/Reservations/CreateReservationTest.php`, `AddUnitTest.php` and `UpdateReservationGroupTest.php`

## What changes for short-term rentals

Each unit uses Roommah's existing stay, night, check-in and folio records. Beds, packages and city-ledger company bookings follow their feature rows.

## Behaviour

Staff select a booker, add unit lines with independent dates, plan and occupants, and save the entire booking in one transaction. The group page links to each stay. Staff can edit group details and add units while the reservation has an active stay. Check-in, cancellation and checkout remain per unit.

## Rules

- The group label falls back to the booker's name. Count the member stays to establish group size. Accept Each pays, Master pays for room, or Master pays for all charges. The routing slice applies billing to future postings and guards changes when the master holds payments.
- Lock property unit types in ID order. A refusal identifies the failed unit line and rolls back the whole booking, including its number.
- Validate age, plan, available unit, restrictions, dates, and any active unit-only discount on the current property.
- The optional per-unit override total is nonnegative with cent precision. Keep quote components. Spread RM100.00 across three nights as RM33.33, RM33.33, RM33.34. Apply catalogue discounts in the folio slice.

## Data

`stay_groups` stores one booker reference, reference number, optional label, billing mode and booking source. `stays.stay_group_id` links existing stays. Keep every rate component and override on its night. Keep payments and ledger lines immutable.

## Pages and routes

`GET /p/{code}/stay-groups/create`, `POST /p/{code}/stay-groups`, `GET|PUT /p/{code}/stay-groups/{group}` and `POST /p/{code}/stay-groups/{group}/stays`.

## Tests

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `TestGroupBookingRollsBackAllUnits` | `CreateReservationTest.php` | Refused line rolls back the group and all stays |
| `TestGroupBookingSplitsOverrideAcrossNights` | `AddUnitTest.php` | RM100.00 becomes 33.33, 33.33, 33.34 |
| `TestStaffAddsGroupUnit` | `AddUnitTest.php` | Staggered dates and closed reservation refusal |

## Open questions

None.
