# Reservation add-ons

**Scope:** Port from [features.md](../features.md).
**Status:** Done

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs `docs/12-reservations/04-add-ons.md` and `docs/13-folio/02-posting-charges.md`
- Code `app/Actions/Reservations/AddUnitAddOn.php`, `RemoveUnitAddOn.php` and `app/Actions/NightAudit/PostScheduledAddOns.php`
- Tests `tests/Feature/Reservations/AddUnitAddOnTest.php`, `RemoveUnitAddOnTest.php` and `tests/Feature/Folio/PostScheduledAddOnsTest.php`

## What changes for short-term rentals

Use Roommah's stays as the unit of service. Package, transportation, beds and company-portal flows follow their own feature rows.

## Behaviour

Reservation staff add or remove unposted extras on a stay. Add-ons are saved with the booking when requested. Staff can decline items marked auto-add on the new booking. Check-in posts undated add-ons. Night audit posts dated add-ons on the service date for checked-in stays.

## Rules

- Nightly items have one row per remaining night. Per-guest quantities use occupancy. For per-guest child prices, emit one line per paid band. Breakfast at RM30.00 for two adults, age 6 at 50% and age 2 Free, records two at RM30.00 and one at RM15.00.
- Store the approved unit price at booking. An item priced RM50.00 remains RM50.00 after a catalogue change to RM80.00. Only items that permit an override or lack a default may take a different price.
- A dated service must fall in the stay and on or after the business date. On a checked-in stay an undated extra takes the current business date.
- Two units of an add-on priced RM20.00 post RM40.00 plus RM4.00 tax at 10%. The server determines taxes and prices, and uses `addon:{id}` for the unique ledger key. Posted rows stay linked to their original line. Corrections reverse that line.
- Refuse changes to closed stays. Preserve cancelled stays' extras as history. Night audit records a refusal against its step and attempts remaining due add-ons.

## Data

`stay_add_ons` stores charge-item references, saved unit prices, quantities, dates, optional age groups and posted line references. Require property membership through the parent stay. Do not store line totals.

## Pages and routes

Stay summary add-ons panel, staff booking form extras, and `POST|DELETE /p/{code}/stays/{stay}/add-ons[/{addOn}]`. Add-on settings use the existing charge item catalogue.

## Tests

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `TestStayAddOnsPriceSnapshotAndNightRows` | `AddUnitAddOnTest.php` | Nightly quantities and RM50.00 price snapshot |
| `TestScheduledAddOnPostsOnceWithTax` | `PostScheduledAddOnsTest.php` | RM40.00 plus RM4.00 tax |
| `TestStaffBookingAutoAddOn` | `AddUnitAddOnTest.php` | Auto-add, optional decline and saved booking |
| `TestStayAddOnsPricePerGuestByAge` | `AddUnitAddOnTest.php` | Two RM30.00 adult servings, one RM15.00 child serving and a free infant |

## Open questions

None.
